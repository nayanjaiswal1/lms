package paths

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/notifications"
)

const (
	remindTimeLayout = "15:04"
	// NotifTypePathReminder is the notifications.type of a daily path reminder.
	NotifTypePathReminder = "path_reminder"
	pathReminderTitleFmt  = "Day %d is waiting: %s"
	pathReminderLinkFmt   = "/paths/%s"
)

// SetRemindRequest is the body for PATCH /api/paths/:id/remind; null clears the reminder.
type SetRemindRequest struct {
	RemindTime *string `json:"remind_time"` // HH:MM, the user's local time
}

// ValidRemindTime reports whether s is a zero-padded 24-hour HH:MM.
func ValidRemindTime(s string) bool {
	t, err := time.Parse(remindTimeLayout, s)
	return err == nil && t.Format(remindTimeLayout) == s
}

// RemindTime returns userID's reminder time ("HH:MM") for pathID, nil when unset or they don't track it.
func (r *Repo) RemindTime(ctx context.Context, userID, pathID string) (*string, error) {
	var t *string
	err := r.pool.QueryRow(ctx,
		`SELECT to_char(remind_time, 'HH24:MI') FROM user_paths WHERE user_id = $1 AND path_id = $2`, userID, pathID).Scan(&t)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("paths: get remind time: %w", err)
	}
	return t, nil
}

// SetRemindTime sets (or, with nil, clears) userID's own reminder time for pathID; ErrNotFound when they don't track it.
func (r *Repo) SetRemindTime(ctx context.Context, userID, pathID string, hhmm *string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE user_paths SET remind_time = $3::time WHERE user_id = $1 AND path_id = $2`, userID, pathID, hhmm)
	if err != nil {
		return fmt.Errorf("paths: set remind time: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetRemind handles PATCH /api/paths/:id/remind — the caller's own reminder time; 404 when they don't track the path.
func (h *Handler) SetRemind(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SetRemindRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.RemindTime != nil && !ValidRemindTime(*req.RemindTime) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"remind_time": "remind_time must be a time as HH:MM (24-hour) or null.",
		})
		return
	}
	pathID := chi.URLParam(r, "id")
	if err := h.repo.SetRemindTime(r.Context(), claims.UserID, pathID, req.RemindTime); err != nil {
		writeDomainError(w, err)
		return
	}
	path, err := h.repo.GetPath(r.Context(), pathID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

// Reminders sends the daily path reminders.
type Reminders struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

// NewReminders constructs Reminders.
func NewReminders(pool *pgxpool.Pool, notif *notifications.Service) *Reminders {
	return &Reminders{pool: pool, notif: notif}
}

type reminderCandidate struct {
	UserID, PathID, Slug, Title, OrgID, Timezone, StartedOn, RemindTime string
}

// reminderCandidates lists every opted-in tracked path with a start date; the org is the path's, else the
// user's first active one (notifications need an org).
func (s *Reminders) reminderCandidates(ctx context.Context) ([]reminderCandidate, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT up.user_id, p.id, p.slug, p.name, COALESCE(p.org_id, om.org_id)::text,
		        COALESCE(NULLIF(prof.timezone, ''), 'UTC'), up.started_on::text, to_char(up.remind_time, 'HH24:MI')
		   FROM user_paths up
		   JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
		   LEFT JOIN user_profiles prof ON prof.user_id = up.user_id
		   LEFT JOIN LATERAL (SELECT org_id FROM org_members
		                       WHERE user_id = up.user_id AND status = 'active' ORDER BY joined_at LIMIT 1) om ON true
		  WHERE up.remind_time IS NOT NULL AND up.started_on IS NOT NULL AND COALESCE(p.org_id, om.org_id) IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("paths: reminder candidates: %w", err)
	}
	defer rows.Close()
	var out []reminderCandidate
	for rows.Next() {
		var c reminderCandidate
		if err := rows.Scan(&c.UserID, &c.PathID, &c.Slug, &c.Title, &c.OrgID, &c.Timezone, &c.StartedOn, &c.RemindTime); err != nil {
			return nil, fmt.Errorf("paths: scan reminder candidate: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// openDue counts the user's not-done scheduled items due on localDate and before it.
func (s *Reminders) openDue(ctx context.Context, c reminderCandidate, localDate string) (today, overdue int, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE $3::date - $4::date = si.day_offset),
		        COUNT(*) FILTER (WHERE $3::date - $4::date > si.day_offset)
		   FROM path_items si
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		  WHERE si.path_id = $1 AND si.day_offset IS NOT NULL AND $3::date - $4::date >= si.day_offset
		    AND COALESCE(upp.status, 'todo') <> 'done'`,
		c.PathID, c.UserID, localDate, c.StartedOn).Scan(&today, &overdue)
	if err != nil {
		return 0, 0, fmt.Errorf("paths: open due items: %w", err)
	}
	return today, overdue, nil
}

// reminderBody is neutral by design: what is waiting today and a note that earlier items carried over.
func reminderBody(today, overdue int) string {
	body := "Nothing new today"
	if today > 0 {
		body = fmt.Sprintf("%d item(s) for today", today)
	}
	if overdue > 0 {
		body += fmt.Sprintf("; %d carried over", overdue)
	}
	return body
}

// Run sends one reminder per user path whose chosen hour is the current local hour and that still has open
// due items. The unique (user, dedupe key) makes a repeated pass the same day a no-op.
// ponytail: matched on the hour, so a 08:30 choice fires at the 08:00 tick; add a sub-hour cron if that matters.
func (s *Reminders) Run(ctx context.Context, now time.Time) (sent int, err error) {
	cands, err := s.reminderCandidates(ctx)
	if err != nil {
		return 0, err
	}
	for _, c := range cands {
		loc, lerr := time.LoadLocation(c.Timezone)
		if lerr != nil {
			loc = time.UTC
		}
		local := now.In(loc)
		if local.Format("15") != c.RemindTime[:2] {
			continue
		}
		localDate := local.Format(time.DateOnly)
		today, overdue, err := s.openDue(ctx, c, localDate)
		if err != nil {
			return sent, err
		}
		if today+overdue == 0 {
			continue
		}
		started, _ := time.Parse(time.DateOnly, c.StartedOn)
		localDay, _ := time.Parse(time.DateOnly, localDate)
		day := int(localDay.Sub(started).Hours()/24) + 1
		if err := s.notify(ctx, c, localDate, day, today, overdue); err != nil {
			slog.ErrorContext(ctx, "paths: path reminder failed", "user_id", c.UserID, "path_id", c.PathID, "error", err)
			continue
		}
		sent++
	}
	return sent, nil
}

func (s *Reminders) notify(ctx context.Context, c reminderCandidate, localDate string, day, today, overdue int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: reminder begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	body := reminderBody(today, overdue)
	link := fmt.Sprintf(pathReminderLinkFmt, c.Slug)
	entity := "path"
	if err := s.notif.Notify(ctx, tx, notifications.New{
		OrgID: c.OrgID, UserID: c.UserID, Type: NotifTypePathReminder,
		Title: fmt.Sprintf(pathReminderTitleFmt, day, c.Title), Body: &body, LinkURL: &link,
		EntityType: &entity, EntityID: &c.PathID, Priority: notifications.PriorityLow,
		DedupeKey: fmt.Sprintf("path-reminder:%s:%s", c.PathID, localDate),
	}); err != nil {
		return fmt.Errorf("paths: reminder notify: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: reminder commit: %w", err)
	}
	return nil
}
