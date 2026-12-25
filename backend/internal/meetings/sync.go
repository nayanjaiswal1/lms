package meetings

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
)

const (
	HandlerSync = "meetings.sync"

	sessionCancelled = "cancelled"
	LinkPending      = "pending"
	linkReady        = "ready"
	linkFailed       = "failed"

	claimLease   = 5 * time.Minute
	maxAttempts  = 8
	maxPerRun    = 100
	maxAttendees = 200
	firstRetry   = time.Minute
	longestRetry = time.Hour
)

var (
	errRoomPending = errors.New("meetings: the provider is still creating the room")
	errPast        = errors.New("meetings: the session is over")
)

type Syncer struct{ svc *Service }

func NewSyncer(svc *Service) *Syncer { return &Syncer{svc: svc} }

type linkJob struct {
	sessionID, orgID, provider, title, status string
	agenda, remoteID                          *string
	startsAt, endsAt, lease                   time.Time
	attempts                                  int
}

func (h *Syncer) Handle(ctx context.Context, _ jobs.Job) error {
	for range maxPerRun {
		job, found, err := h.claim(ctx)
		if err != nil || !found {
			return err
		}
		remote, syncErr := h.sync(ctx, job)
		if err := h.finish(ctx, job, remote, syncErr); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("meetings: sync: %w", err)
		}
	}
	return nil
}

func (h *Syncer) claim(ctx context.Context) (linkJob, bool, error) {
	var j linkJob
	err := h.svc.pool.QueryRow(ctx,
		`UPDATE mentor_sessions s SET link_attempts = s.link_attempts + 1, link_next_at = now() + make_interval(secs => $1)
		 FROM (SELECT id FROM mentor_sessions WHERE link_next_at <= now() AND meeting_provider IS NOT NULL
		       ORDER BY link_next_at LIMIT 1 FOR UPDATE SKIP LOCKED) due
		 WHERE s.id = due.id
		 RETURNING s.id, s.org_id, s.meeting_provider, s.title, s.status, s.agenda, s.external_meeting_id,
		           s.starts_at, s.ends_at, s.link_next_at, s.link_attempts`, claimLease.Seconds()).
		Scan(&j.sessionID, &j.orgID, &j.provider, &j.title, &j.status, &j.agenda, &j.remoteID, &j.startsAt, &j.endsAt, &j.lease, &j.attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return linkJob{}, false, nil
	}
	if err != nil {
		return linkJob{}, false, fmt.Errorf("meetings: claim session: %w", err)
	}
	return j, true, nil
}

func (h *Syncer) sync(ctx context.Context, j linkJob) (Remote, error) {
	p, err := h.svc.find(j.provider)
	if err != nil {
		return Remote{}, err
	}
	if j.status != sessionCancelled && !j.endsAt.After(time.Now()) {
		return Remote{}, errPast
	}
	token, err := h.svc.accessToken(ctx, j.orgID, p)
	if err != nil {
		return Remote{}, err
	}
	api := &API{client: h.svc.client, token: token}
	remote, err := h.apply(ctx, api, p, j)
	if hasStatus(err, http.StatusUnauthorized) {
		h.svc.dropAccessToken(ctx, j.orgID, p.name)
	}
	return remote, err
}

func (h *Syncer) apply(ctx context.Context, api *API, p provider, j linkJob) (Remote, error) {
	remoteID := ""
	if j.remoteID != nil {
		remoteID = *j.remoteID
	}
	if j.status == sessionCancelled {
		return Remote{ID: remoteID}, p.api.Remove(ctx, api, j.sessionID, remoteID)
	}
	attendees, err := h.attendees(ctx, j.sessionID)
	if err != nil {
		return Remote{}, err
	}
	m := Meeting{SessionID: j.sessionID, Title: j.title, StartsAt: j.startsAt, EndsAt: j.endsAt, Attendees: attendees}
	if j.agenda != nil {
		m.Agenda = *j.agenda
	}
	remote, err := p.api.Ensure(ctx, api, m, remoteID)
	if err != nil {
		return Remote{}, err
	}
	if remote.URL == "" {
		return remote, errRoomPending
	}
	if !strings.HasPrefix(remote.URL, "https://") {
		return Remote{ID: remote.ID}, errors.New("meetings: the provider returned an unusable link")
	}
	return remote, nil
}

func (h *Syncer) attendees(ctx context.Context, sessionID string) ([]string, error) {
	rows, err := h.svc.pool.Query(ctx,
		`SELECT u.email FROM mentor_sessions s
		 JOIN users u ON u.id = s.mentor_id OR u.id = s.student_id
		   OR (s.group_id IS NOT NULL AND EXISTS (SELECT 1 FROM group_members gm WHERE gm.group_id = s.group_id AND gm.user_id = u.id))
		 WHERE s.id = $1 ORDER BY (u.id = s.mentor_id) DESC, u.email LIMIT $2`, sessionID, maxAttendees)
	if err != nil {
		return nil, fmt.Errorf("meetings: attendees: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("meetings: attendees: %w", err)
	}
	return out, nil
}

func retryIn(attempts int) time.Duration {
	return min(firstRetry<<(max(attempts, 1)-1), longestRetry)
}

func explain(err error) (message string, final bool) {
	switch {
	case errors.Is(err, errPast):
		return "The session ended before a link could be created.", true
	case errors.Is(err, errReconnect), errors.Is(err, ErrNotConnected):
		return "The meeting account is no longer connected. An organization admin must reconnect it.", true
	case errors.Is(err, ErrNotConfigured):
		return "This meeting provider is no longer available.", true
	case errors.Is(err, errRoomPending):
		return "The meeting provider is still creating the room.", false
	default:
		return "The meeting provider did not accept the request.", false
	}
}

func (h *Syncer) finish(ctx context.Context, j linkJob, remote Remote, syncErr error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	status, message := linkReady, ""
	var next *time.Time
	if syncErr != nil {
		var final bool
		message, final = explain(syncErr)
		status = linkFailed
		if !final && j.attempts < maxAttempts {
			at := time.Now().Add(retryIn(j.attempts))
			status, next = LinkPending, &at
		}
		slog.WarnContext(ctx, "meetings: session link not in sync", "session", j.sessionID, "provider", j.provider, "attempt", j.attempts, "status", status, "error", syncErr)
	}
	return h.svc.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE mentor_sessions SET
			   external_meeting_id = COALESCE(NULLIF($2, ''), external_meeting_id),
			   meeting_url = CASE WHEN status = 'cancelled' THEN meeting_url ELSE COALESCE(NULLIF($3, ''), meeting_url) END,
			   link_status = CASE WHEN link_next_at = $4 THEN $5 ELSE link_status END,
			   link_error = CASE WHEN link_next_at = $4 THEN $6 ELSE link_error END,
			   link_next_at = CASE WHEN link_next_at = $4 THEN $7 ELSE now() END,
			   updated_at = now()
			 WHERE id = $1`, j.sessionID, remote.ID, remote.URL, j.lease, status, message, next); err != nil {
			return fmt.Errorf("save link: %w", err)
		}
		if remote.URL == "" {
			return nil
		}
		if _, err := tx.Exec(ctx,
			`UPDATE calendar_events SET meeting_url = $3, updated_at = now()
			 WHERE org_id = $1 AND entity_type = 'mentor_session' AND entity_id = $2 AND meeting_url IS DISTINCT FROM $3`,
			j.orgID, j.sessionID, remote.URL); err != nil {
			return fmt.Errorf("save calendar link: %w", err)
		}
		return nil
	})
}
