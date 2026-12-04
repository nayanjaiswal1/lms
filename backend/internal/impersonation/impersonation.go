package impersonation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
)

const (
	CookieName = "view_as"

	TTL = 30 * time.Minute

	ReasonMax = 500

	EndPath = "/api/auth/view-as/end"

	ActionStarted = "user.view_as_started"
	ActionEnded   = "user.view_as_ended"
	ActionExpired = "user.view_as_expired"

	roleSuperAdmin = "super_admin"
	roleUser       = "user"
	listLimit      = 50
)

var (
	ErrNotFound     = errors.New("user not found")
	ErrSelf         = errors.New("cannot view your own account")
	ErrStaffTarget  = errors.New("cannot view a platform staff account")
	ErrErased       = errors.New("account has been erased")
	ErrReason       = errors.New("a reason is required")
	ErrReasonLength = errors.New("reason is too long")
	ErrNoSession    = errors.New("no active view-as session")
)

type Session struct {
	ID        string     `json:"id"`
	ActorID   string     `json:"-"`
	TargetID  string     `json:"-"`
	Reason    string     `json:"reason"`
	StartedAt time.Time  `json:"started_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	EndedAt   *time.Time `json:"ended_at"`
}

type Store struct {
	pool *pgxpool.Pool

	erasedReason string
}

func NewStore(pool *pgxpool.Pool, erasedReason string) *Store {
	return &Store{pool: pool, erasedReason: erasedReason}
}

func (s *Store) Start(ctx context.Context, actorID, targetID, reason string) (*Session, error) {
	reason = strings.TrimSpace(reason)
	switch {
	case reason == "":
		return nil, ErrReason
	case len([]rune(reason)) > ReasonMax:
		return nil, ErrReasonLength
	case actorID == targetID:
		return nil, ErrSelf
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("impersonation: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var role, status, statusReason string
	err = tx.QueryRow(ctx,
		`SELECT platform_role, status, COALESCE(status_reason, '') FROM users WHERE id = $1 FOR SHARE`, targetID,
	).Scan(&role, &status, &statusReason)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("impersonation: load target: %w", err)
	}
	if role != roleUser {
		return nil, ErrStaffTarget
	}
	if statusReason == s.erasedReason {
		return nil, ErrErased
	}

	if err := closeOpen(ctx, tx, actorID); err != nil {
		return nil, err
	}

	var sess Session
	err = tx.QueryRow(ctx,
		`INSERT INTO impersonation_sessions (actor_user_id, target_user_id, reason, expires_at)
		 VALUES ($1, $2, $3, now() + $4::interval)
		 RETURNING id::text, actor_user_id::text, target_user_id::text, reason, started_at, expires_at, ended_at`,
		actorID, targetID, reason, fmt.Sprintf("%d seconds", int(TTL.Seconds())),
	).Scan(&sess.ID, &sess.ActorID, &sess.TargetID, &sess.Reason, &sess.StartedAt, &sess.ExpiresAt, &sess.EndedAt)
	if err != nil {
		return nil, fmt.Errorf("impersonation: insert: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: actorID, Action: ActionStarted, TargetType: platformaudit.TargetUser, TargetID: targetID,
		After: map[string]any{"session_id": sess.ID, "reason": reason, "expires_at": sess.ExpiresAt},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("impersonation: commit: %w", err)
	}
	return &sess, nil
}

func closeOpen(ctx context.Context, tx pgx.Tx, actorID string) error {
	rows, err := tx.Query(ctx,
		`UPDATE impersonation_sessions
		    SET ended_at = LEAST(now(), expires_at)
		  WHERE actor_user_id = $1 AND ended_at IS NULL
		RETURNING id::text, target_user_id::text, expires_at <= now()`, actorID)
	if err != nil {
		return fmt.Errorf("impersonation: close open: %w", err)
	}
	type closed struct {
		id, target string
		expired    bool
	}
	closedRows, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (closed, error) {
		var c closed
		return c, r.Scan(&c.id, &c.target, &c.expired)
	})
	if err != nil {
		return fmt.Errorf("impersonation: close open: %w", err)
	}
	for _, c := range closedRows {
		action := ActionEnded
		if c.expired {
			action = ActionExpired
		}
		if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: action, TargetType: platformaudit.TargetUser, TargetID: c.target,
			After: map[string]any{"session_id": c.id},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) End(ctx context.Context, actorID, sessionID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("impersonation: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	var target string
	var expired bool
	err = tx.QueryRow(ctx,
		`UPDATE impersonation_sessions
		    SET ended_at = LEAST(now(), expires_at)
		  WHERE id = $1 AND actor_user_id = $2 AND ended_at IS NULL
		RETURNING target_user_id::text, expires_at <= now()`, sessionID, actorID,
	).Scan(&target, &expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoSession
	}
	if err != nil {
		return fmt.Errorf("impersonation: end: %w", err)
	}
	action := ActionEnded
	if expired {
		action = ActionExpired
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: actorID, Action: action, TargetType: platformaudit.TargetUser, TargetID: target,
		After: map[string]any{"session_id": sessionID},
	}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("impersonation: commit: %w", err)
	}
	return nil
}

type Active struct {
	Session
	TargetOrgID   string
	TargetOrgRole string
}

func (s *Store) Lookup(ctx context.Context, actorID, sessionID, defaultOrgID string) (*Active, error) {
	var a Active
	err := s.pool.QueryRow(ctx,
		`SELECT i.id::text, i.actor_user_id::text, i.target_user_id::text, i.reason, i.started_at, i.expires_at, i.ended_at,
		        COALESCE(m.org_id::text, ''), COALESCE(m.role, '')
		   FROM impersonation_sessions i
		   JOIN users actor  ON actor.id  = i.actor_user_id  AND actor.platform_role = $3
		   JOIN users target ON target.id = i.target_user_id AND target.platform_role = $4
		   LEFT JOIN org_members m ON m.user_id = i.target_user_id AND m.status = 'active'
		        AND m.org_id = COALESCE(
		              (SELECT x.org_id FROM org_members x WHERE x.org_id = target.active_org_id AND x.user_id = target.id AND x.status = 'active'),
		              NULLIF($5, '')::uuid)
		  WHERE i.id = $1 AND i.actor_user_id = $2 AND i.ended_at IS NULL AND i.expires_at > now()`,
		sessionID, actorID, roleSuperAdmin, roleUser, defaultOrgID,
	).Scan(&a.ID, &a.ActorID, &a.TargetID, &a.Reason, &a.StartedAt, &a.ExpiresAt, &a.EndedAt, &a.TargetOrgID, &a.TargetOrgRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("impersonation: lookup: %w", err)
	}
	return &a, nil
}

type Entry struct {
	ID        string    `json:"id"`
	Reason    string    `json:"reason"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
	Open      bool      `json:"open"`
}

func (s *Store) ListForUser(ctx context.Context, userID string) ([]Entry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, reason, started_at, COALESCE(ended_at, expires_at), (ended_at IS NULL AND expires_at > now())
		   FROM impersonation_sessions WHERE target_user_id = $1
		  ORDER BY started_at DESC, id DESC LIMIT $2`, userID, listLimit)
	if err != nil {
		return nil, fmt.Errorf("impersonation: list: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) {
		var e Entry
		return e, r.Scan(&e.ID, &e.Reason, &e.StartedAt, &e.EndedAt, &e.Open)
	})
	if err != nil {
		return nil, fmt.Errorf("impersonation: list: %w", err)
	}
	if out == nil {
		out = []Entry{}
	}
	return out, nil
}

func SafeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}
