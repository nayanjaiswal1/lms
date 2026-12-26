package labs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/labshare"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/storage"
)

const (
	PermAttach = "labs.attach"

	attachRequestTTL  = 5 * time.Minute
	attachDeclineWait = 5 * time.Minute
	attachTokenTTL    = time.Minute

	attachStatusRequested = "requested"
	attachStatusActive    = "active"

	auditTargetLabSession = "lab_session"

	auditRequested    = "lab.attach_requested"
	auditExpired      = "lab.attach_request_expired"
	auditConnected    = "lab.attach_connected"
	auditEnded        = "lab.attach_ended"
	auditRecordingOn  = "lab.recording_started"
	auditRecordingOff = "lab.recording_stopped"
	auditRecordingDel = "lab.recording_deleted"
	auditReplayed     = "lab.recording_replayed"
)

type permissionChecker interface {
	HasPermission(ctx context.Context, userID, orgID, code string) (bool, error)
}

type ShareService struct {
	pool          *pgxpool.Pool
	rdb           *redis.Client
	perms         permissionChecker
	store         storage.PrivateStore
	notifications *notifications.Service
	jwtSecret     string
	jwtIssuer     string
}

func NewShareService(pool *pgxpool.Pool, rdb *redis.Client, perms permissionChecker, store storage.PrivateStore, notif *notifications.Service, jwtSecret, jwtIssuer string) *ShareService {
	return &ShareService{pool: pool, rdb: rdb, perms: perms, store: store, notifications: notif, jwtSecret: jwtSecret, jwtIssuer: jwtIssuer}
}

const watchableBy = `s.org_id = $1 AND s.user_id <> $2 AND NOT s.is_test
	AND EXISTS (SELECT 1 FROM org_members om WHERE om.org_id = $1 AND om.user_id = $2 AND om.status = 'active')
	AND EXISTS (SELECT 1 FROM org_members om WHERE om.org_id = $1 AND om.user_id = s.user_id AND om.status = 'active')
	AND (
		EXISTS (SELECT 1 FROM conversations c
		        WHERE c.org_id = $1 AND c.kind = 'mentorship' AND c.assigned_to = $2
		          AND c.requester_id = s.user_id AND c.status <> 'closed')
		OR EXISTS (SELECT 1 FROM group_members gm
		           WHERE gm.user_id = s.user_id AND gm.role = 'student'
		             AND gm.group_id::text IN (` + groups.MentoredSubtreeSQL + `))
		OR EXISTS (SELECT 1 FROM course_modules cm
		           JOIN courses co ON co.id = cm.course_id AND co.org_id = $1 AND co.creator_id = $2
		           JOIN enrollments e ON e.course_id = co.id AND e.user_id = s.user_id
		           WHERE cm.id = s.module_id)
	)`

func (s *ShareService) mayWatch(ctx context.Context, orgID, mentorID, sessionID string) (bool, error) {
	allowed, err := s.perms.HasPermission(ctx, mentorID, orgID, PermAttach)
	if err != nil {
		return false, fmt.Errorf("labs.share: permission: %w", err)
	}
	if !allowed {
		return false, nil
	}
	var ok bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM lab_sessions s WHERE s.id = $3 AND `+watchableBy+`)`,
		orgID, mentorID, sessionID).Scan(&ok); err != nil {
		return false, fmt.Errorf("labs.share: relationship: %w", err)
	}
	return ok, nil
}

type Attachment struct {
	ID          string     `json:"id"`
	SessionID   string     `json:"session_id"`
	MentorID    string     `json:"mentor_id"`
	MentorName  string     `json:"mentor_name"`
	LearnerName string     `json:"learner_name"`
	LabTitle    string     `json:"lab_title"`
	Status      string     `json:"status"`
	CanWrite    bool       `json:"can_write"`
	RequestedAt time.Time  `json:"requested_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	EndedAt     *time.Time `json:"ended_at"`
	orgID       string
	learnerID   string
}

const attachmentColumns = `a.id::text, a.session_id::text, a.mentor_id::text, u.name, lu.name, l.title, a.status, a.can_write,
	a.requested_at, a.expires_at, a.ended_at, a.org_id::text, s.user_id::text`

const attachmentFrom = ` FROM lab_attachments a
	JOIN lab_sessions s ON s.id = a.session_id
	JOIN users u ON u.id = a.mentor_id
	JOIN users lu ON lu.id = s.user_id
	JOIN lab_definitions l ON l.id = s.lab_id`

func scanAttachment(row pgx.Row) (Attachment, error) {
	var a Attachment
	err := row.Scan(&a.ID, &a.SessionID, &a.MentorID, &a.MentorName, &a.LearnerName, &a.LabTitle, &a.Status, &a.CanWrite,
		&a.RequestedAt, &a.ExpiresAt, &a.EndedAt, &a.orgID, &a.learnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

func (s *ShareService) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("labs.share: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("labs.share: commit: %w", err)
	}
	return nil
}

func auditShare(ctx context.Context, tx pgx.Tx, orgID, actorID, action, sessionID string, detail map[string]any) error {
	after, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("labs.share: encode audit: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state)
		 VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6)`,
		orgID, actorID, action, auditTargetLabSession, sessionID, after); err != nil {
		return fmt.Errorf("labs.share: audit %s: %w", action, err)
	}
	return nil
}

func (a Attachment) auditDetail(reason string) map[string]any {
	d := map[string]any{"attachment_id": a.ID, "mentor_id": a.MentorID, "learner_id": a.learnerID}
	if reason != "" {
		d["reason"] = reason
	}
	return d
}

func pushShareEvent(ctx context.Context, tx pgx.Tx, a Attachment) error {
	if _, err := tx.Exec(ctx,
		`SELECT pg_notify('user_events', p || '|lab_share|' || $2) FROM unnest($1::text[]) AS p`,
		[]string{a.learnerID, a.MentorID}, a.SessionID); err != nil {
		return fmt.Errorf("labs.share: live event: %w", err)
	}
	return nil
}

func (s *ShareService) recheckViewers(ctx context.Context, sessionID string) {
	if err := labshare.Publish(ctx, s.rdb, labshare.ViewerChannel(sessionID), labshare.Message{Kind: labshare.KindCheck}); err != nil {
		slog.WarnContext(ctx, "labs.share: viewer nudge", "session", sessionID, "error", err)
	}
}

func (s *ShareService) Request(ctx context.Context, orgID, mentorID, sessionID string) (Attachment, error) {
	ok, err := s.mayWatch(ctx, orgID, mentorID, sessionID)
	if err != nil {
		return Attachment{}, err
	}
	if !ok {
		return Attachment{}, ErrNotFound
	}
	var a Attachment
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var watchable, declined bool
		if err := tx.QueryRow(ctx,
			`SELECT s.status IN ('running', 'paused') AND s.container_id IS NOT NULL,
			        EXISTS (SELECT 1 FROM lab_attachments a WHERE a.session_id = s.id AND a.mentor_id = $2
			                AND a.status = 'declined' AND a.decided_at > now() - make_interval(secs => $3))
			 FROM lab_sessions s WHERE s.id = $1 FOR UPDATE`,
			sessionID, mentorID, attachDeclineWait.Seconds()).Scan(&watchable, &declined); err != nil {
			return fmt.Errorf("labs.share: load session: %w", err)
		}
		if !watchable {
			return ErrSessionNotRunning
		}
		if declined {
			return ErrAttachDeclined
		}
		if _, err := tx.Exec(ctx,
			`UPDATE lab_attachments SET status = 'expired', ended_at = now()
			 WHERE session_id = $1 AND mentor_id = $2 AND status = 'requested' AND expires_at <= now()`,
			sessionID, mentorID); err != nil {
			return fmt.Errorf("labs.share: expire old request: %w", err)
		}
		tag, err := tx.Exec(ctx,
			`INSERT INTO lab_attachments (org_id, session_id, mentor_id, expires_at)
			 VALUES ($1, $2, $3, now() + make_interval(secs => $4))
			 ON CONFLICT (session_id, mentor_id) WHERE status IN ('requested', 'active') DO NOTHING`,
			orgID, sessionID, mentorID, attachRequestTTL.Seconds())
		if err != nil {
			return fmt.Errorf("labs.share: insert request: %w", err)
		}
		a, err = scanAttachment(tx.QueryRow(ctx,
			`SELECT `+attachmentColumns+attachmentFrom+`
			 WHERE a.session_id = $1 AND a.mentor_id = $2 AND a.status IN ('requested', 'active')`, sessionID, mentorID))
		if err != nil {
			return fmt.Errorf("labs.share: read request: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if err := auditShare(ctx, tx, orgID, mentorID, auditRequested, sessionID, a.auditDetail("")); err != nil {
			return err
		}
		if err := s.notifyRequest(ctx, tx, a); err != nil {
			return err
		}
		return pushShareEvent(ctx, tx, a)
	})
	return a, err
}

func (s *ShareService) notifyRequest(ctx context.Context, tx pgx.Tx, a Attachment) error {
	if s.notifications == nil {
		return nil
	}
	if err := s.notifications.Notify(ctx, tx, notifications.New{
		OrgID: a.orgID, UserID: a.learnerID, ActorUserID: &a.MentorID,
		Type:       "lab_attach_requested",
		Title:      a.MentorName + " asks to watch your lab terminal",
		Body:       strPtr("Nothing is shared until you accept in the lab."),
		LinkURL:    strPtr("/labs/sessions/" + a.SessionID),
		EntityType: strPtr(auditTargetLabSession), EntityID: &a.SessionID,
		Priority:  notifications.PriorityHigh,
		DedupeKey: "lab-attach:" + a.ID,
	}); err != nil {
		return fmt.Errorf("labs.share: notify learner: %w", err)
	}
	return nil
}

type learnerAction struct {
	from  string
	set   string
	audit string
}

var learnerActions = map[string]learnerAction{
	"accept":  {attachStatusRequested, `status = 'active', decided_at = now()`, "lab.attach_accepted"},
	"decline": {attachStatusRequested, `status = 'declined', decided_at = now(), ended_at = now()`, "lab.attach_declined"},
	"grant":   {attachStatusActive, `can_write = true`, "lab.attach_typing_granted"},
	"revoke":  {attachStatusActive, `can_write = false`, "lab.attach_typing_revoked"},
	"end":     {attachStatusActive, `status = 'ended', can_write = false, ended_at = now()`, auditEnded},
}

func (s *ShareService) Decide(ctx context.Context, learnerID, attachmentID, action string) (Attachment, error) {
	act, ok := learnerActions[action]
	if !ok {
		return Attachment{}, ErrNotFound
	}
	return s.change(ctx, act, learnerID, "ended_by_learner", attachmentID,
		`s.user_id = $3 AND (a.status <> 'requested' OR a.expires_at > now())`)
}

func (s *ShareService) Leave(ctx context.Context, mentorID, attachmentID string) (Attachment, error) {
	act := learnerActions["end"]
	a, err := s.change(ctx, act, mentorID, "left", attachmentID, `a.mentor_id = $3`)
	if !errors.Is(err, ErrAttachNotOpen) {
		return a, err
	}
	act.from = attachStatusRequested
	return s.change(ctx, act, mentorID, "request_withdrawn", attachmentID, `a.mentor_id = $3`)
}

func (s *ShareService) change(ctx context.Context, act learnerAction, actorID, endReason, attachmentID, owns string) (Attachment, error) {
	var a Attachment
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE lab_attachments a SET `+act.set+` FROM lab_sessions s
			 WHERE a.id = $1 AND s.id = a.session_id AND a.status = $2 AND `+owns,
			attachmentID, act.from, actorID)
		if err != nil {
			return fmt.Errorf("labs.share: update attachment: %w", err)
		}
		a, err = scanAttachment(tx.QueryRow(ctx,
			`SELECT `+attachmentColumns+attachmentFrom+` WHERE a.id = $1 AND $2::uuid IN (a.mentor_id, s.user_id)`,
			attachmentID, actorID))
		if err != nil {
			return fmt.Errorf("labs.share: read attachment: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrAttachNotOpen
		}
		reason := ""
		if act.audit == auditEnded {
			reason = endReason
		}
		if err := auditShare(ctx, tx, a.orgID, actorID, act.audit, a.SessionID, a.auditDetail(reason)); err != nil {
			return err
		}
		return pushShareEvent(ctx, tx, a)
	})
	if err != nil {
		return Attachment{}, err
	}
	s.recheckViewers(ctx, a.SessionID)
	return a, nil
}

func (s *ShareService) MentorAttachment(ctx context.Context, orgID, mentorID, attachmentID string) (Attachment, error) {
	a, err := scanAttachment(s.pool.QueryRow(ctx,
		`SELECT `+attachmentColumns+attachmentFrom+` WHERE a.id = $1 AND a.mentor_id = $2 AND a.org_id = $3`,
		attachmentID, mentorID, orgID))
	if err != nil {
		return a, fmt.Errorf("labs.share: read own attachment: %w", err)
	}
	return a, nil
}

type attachTokenClaims struct {
	wsTokenClaims
	AttachmentID string `json:"attachment_id"`
}

func (s *ShareService) MintToken(ctx context.Context, orgID, mentorID, attachmentID string) (string, error) {
	a, err := s.MentorAttachment(ctx, orgID, mentorID, attachmentID)
	if err != nil {
		return "", err
	}
	if a.Status != attachStatusActive {
		return "", ErrAttachNotOpen
	}
	ok, err := s.mayWatch(ctx, orgID, mentorID, a.SessionID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrForbidden
	}
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, attachTokenClaims{
		wsTokenClaims: wsTokenClaims{
			SessionID: a.SessionID, UserID: mentorID, Type: labshare.TokenType,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(now.Add(attachTokenTTL)), IssuedAt: jwt.NewNumericDate(now), Issuer: s.jwtIssuer,
			},
		},
		AttachmentID: a.ID,
	}).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("labs.share: sign token: %w", err)
	}
	if err := s.inTx(ctx, func(tx pgx.Tx) error {
		return auditShare(ctx, tx, orgID, mentorID, auditConnected, a.SessionID, a.auditDetail(""))
	}); err != nil {
		return "", err
	}
	if err := s.rdb.Set(ctx, WSTokenKeyPrefix+authtoken.Hash(token), a.SessionID, attachTokenTTL).Err(); err != nil {
		return "", fmt.Errorf("labs.share: register token: %w", err)
	}
	return token, nil
}

type WatchableSession struct {
	SessionID    string    `json:"session_id"`
	LearnerID    string    `json:"learner_id"`
	LearnerName  string    `json:"learner_name"`
	LabTitle     string    `json:"lab_title"`
	Status       string    `json:"status"`
	StartedAt    time.Time `json:"started_at"`
	AttachmentID *string   `json:"attachment_id"`
	AttachStatus *string   `json:"attach_status"`
}

func (s *ShareService) WatchableSessions(ctx context.Context, orgID, mentorID string, p pagination.Params) (pagination.Page[WatchableSession], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[WatchableSession]{
		Select: `SELECT s.id::text, u.id::text, u.name, l.title, s.status, s.started_at, a.id::text, a.status
			FROM lab_sessions s
			JOIN users u ON u.id = s.user_id
			JOIN lab_definitions l ON l.id = s.lab_id
			LEFT JOIN lab_attachments a ON a.session_id = s.id AND a.mentor_id = $2
			     AND (a.status = 'active' OR (a.status = 'requested' AND a.expires_at > now()))
			WHERE s.status IN ('running', 'paused') AND s.container_id IS NOT NULL AND ` + watchableBy,
		Args: []any{orgID, mentorID}, TimeCol: "s.started_at", IDCol: "s.id",
		Scan: func(rows pgx.Rows) (WatchableSession, error) {
			var v WatchableSession
			err := rows.Scan(&v.SessionID, &v.LearnerID, &v.LearnerName, &v.LabTitle, &v.Status, &v.StartedAt, &v.AttachmentID, &v.AttachStatus)
			return v, err
		},
		Key: func(v WatchableSession) (time.Time, string) { return v.StartedAt, v.SessionID },
	})
	if err != nil {
		return page, fmt.Errorf("labs.share: list sessions: %w", err)
	}
	return page, nil
}

type SessionSharing struct {
	Attachments []Attachment     `json:"attachments"`
	Recording   RecordingControl `json:"recording"`
}

func (s *ShareService) Sharing(ctx context.Context, learnerID, sessionID string) (SessionSharing, error) {
	out := SessionSharing{}
	if err := s.ownSession(ctx, learnerID, sessionID); err != nil {
		return out, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+attachmentColumns+attachmentFrom+`
		 WHERE a.session_id = $1 AND (a.status = 'active' OR (a.status = 'requested' AND a.expires_at > now()))
		 ORDER BY a.requested_at LIMIT 50`, sessionID)
	if err != nil {
		return out, fmt.Errorf("labs.share: list attachments: %w", err)
	}
	out.Attachments, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Attachment, error) { return scanAttachment(r) })
	if err != nil {
		return out, fmt.Errorf("labs.share: scan attachments: %w", err)
	}
	out.Recording, err = s.recordingControl(ctx, sessionID)
	return out, err
}

func (s *ShareService) ownSession(ctx context.Context, learnerID, sessionID string) error {
	var one int
	err := s.pool.QueryRow(ctx, `SELECT 1 FROM lab_sessions WHERE id = $1 AND user_id = $2`, sessionID, learnerID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("labs.share: own session: %w", err)
	}
	return nil
}
