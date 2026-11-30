package auth

import (
	"context"
	"fmt"
	"time"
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
// The families refreshed longest ago are revoked first.
func (h *Handler) createSessionFamily(ctx context.Context, s newSession) error {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("auth: begin session: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// NO KEY UPDATE: does not block inserts that only reference the user row.
	// The limit is read after the lock, in its own statement.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, s.UserID); err != nil {
		return fmt.Errorf("auth: lock user: %w", err)
	}
	var limit int
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(u.max_sessions, pl.numeric_value, $3)
		 FROM users u
		 LEFT JOIN plan_limits pl ON pl.tier_id = u.tier_id AND pl.feature_key = $2 AND pl.kind = 'quota'
		 WHERE u.id = $1`,
		s.UserID, LoginSessionsQuotaKey, DefaultLoginSessions,
	).Scan(&limit); err != nil {
		return fmt.Errorf("auth: session limit: %w", err)
	}

	// Wait out in-flight refreshes before choosing what to revoke. A refresh
	// inserts a replacement row that a statement already waiting on the old row
	// cannot see; the next statement can.
	if _, err := tx.Exec(ctx,
		`SELECT 1 FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL FOR UPDATE`, s.UserID,
	); err != nil {
		return fmt.Errorf("auth: lock live tokens: %w", err)
	}

	// Keep limit-1 live families, leaving room for the one inserted below. One
	// statement, so a user far over a lowered limit is brought under it at once.
	if _, err := tx.Exec(ctx,
		`WITH active AS (
		   SELECT family_id, MAX(created_at) AS refreshed_at
		   FROM refresh_tokens
		   WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
		   GROUP BY family_id
		 ), keep AS (
		   SELECT family_id FROM active
		   ORDER BY refreshed_at DESC
		   LIMIT GREATEST($2::int - 1, 0)
		 )
		 UPDATE refresh_tokens SET revoked_at = now()
		 WHERE user_id = $1
		   AND revoked_at IS NULL
		   AND family_id IN (SELECT family_id FROM active EXCEPT SELECT family_id FROM keep)`,
		s.UserID, limit,
	); err != nil {
		return fmt.Errorf("auth: enforce session limit: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, device_hint, ip)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		s.UserID, s.TokenHash, s.ExpiresAt, s.FamilyID, s.DeviceHint, s.IP,
	); err != nil {
		return fmt.Errorf("auth: insert refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("auth: commit session: %w", err)
	}
	return nil
}
