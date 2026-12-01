package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/session"
)

// The sign-in session limit is users.max_sessions (per-user override), else the
// user's plan_limits row for LoginSessionsQuotaKey, else DefaultLoginSessions.
// The constants live here because entitlements imports auth.
const (
	LoginSessionsQuotaKey = "login_sessions"
	DefaultLoginSessions  = 2
	MinLoginSessions      = 1
	// MaxLoginSessions matches users_max_sessions_check (migration 055).
	MaxLoginSessions = 100
)

// newSession is the refresh-token row that starts a session family.
type newSession struct {
	UserID, TokenHash, FamilyID, DeviceHint, IP string
	ExpiresAt                                   time.Time
}

// createSessionFamily makes room under the user's session limit and inserts the
// new family in one transaction. The user row lock serialises concurrent
// sign-ins, which could otherwise both pass the check and exceed the limit.
// The families refreshed longest ago are revoked first; their ids are returned.
func (h *Handler) createSessionFamily(ctx context.Context, s newSession) (evicted []string, err error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: begin session: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// NO KEY UPDATE: does not block inserts that only reference the user row.
	// The limit is read after the lock, in its own statement.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, s.UserID); err != nil {
		return nil, fmt.Errorf("auth: lock user: %w", err)
	}
	var limit int
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(u.max_sessions, pl.numeric_value, $3)
		 FROM users u
		 LEFT JOIN plan_limits pl ON pl.tier_id = u.tier_id AND pl.feature_key = $2 AND pl.kind = 'quota'
		 WHERE u.id = $1`,
		s.UserID, LoginSessionsQuotaKey, DefaultLoginSessions,
	).Scan(&limit); err != nil {
		return nil, fmt.Errorf("auth: session limit: %w", err)
	}

	// Wait out in-flight refreshes before choosing what to revoke, so the
	// choice sees when each session was really last refreshed.
	if _, err := tx.Exec(ctx,
		`SELECT 1 FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL FOR UPDATE`, s.UserID,
	); err != nil {
		return nil, fmt.Errorf("auth: lock live tokens: %w", err)
	}

	// Keep limit-1 live families, leaving room for the one inserted below; a
	// user far over a lowered limit is brought under it at once.
	rows, err := tx.Query(ctx,
		`SELECT family_id::text FROM refresh_tokens
		 WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
		 GROUP BY family_id
		 ORDER BY MAX(created_at) DESC
		 OFFSET GREATEST($2::int - 1, 0)`,
		s.UserID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("auth: choose sessions to evict: %w", err)
	}
	victims, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("auth: choose sessions to evict: %w", err)
	}
	if evicted, err = session.RevokeFamilies(ctx, tx, s.UserID, victims); err != nil {
		return nil, fmt.Errorf("auth: enforce session limit: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, device_hint, ip)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		s.UserID, s.TokenHash, s.ExpiresAt, s.FamilyID, s.DeviceHint, s.IP,
	); err != nil {
		return nil, fmt.Errorf("auth: insert refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("auth: commit session: %w", err)
	}
	return evicted, nil
}

// warnSessionsEvicted tells the account owner that this sign-in ended another
// session: a security-trail entry and a queued email. Best effort, because the
// sign-in has already committed. signInFamilyID keys the email so a sign-in
// warns once.
func (h *Handler) warnSessionsEvicted(r *http.Request, userID, email, signInFamilyID string) {
	authevents.Emit(r.Context(), h.pool, r, userID, authevents.SessionEvicted)
	if err := h.enqueueAuthEmail(context.WithoutCancel(r.Context()), emailTypeSessionEvicted, email, "",
		"session-evicted:"+signInFamilyID,
	); err != nil {
		slog.ErrorContext(r.Context(), "auth: enqueue session evicted email", "user_id", userID, "error", err)
	}
}
