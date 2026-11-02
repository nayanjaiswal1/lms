package session

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// execer is satisfied by pgx.Tx and *pgxpool.Pool.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// RevokeUserSessions ends every session of userID in the caller's transaction:
// all refresh tokens are revoked and session_version is bumped so live access
// tokens die too. Callers invalidate the version cache after commit.
func RevokeUserSessions(ctx context.Context, db execer, userID string) error {
	if _, err := db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID,
	); err != nil {
		return fmt.Errorf("revoke refresh tokens: %w", err)
	}
	if _, err := db.Exec(ctx,
		`UPDATE users SET session_version = session_version + 1 WHERE id = $1`, userID,
	); err != nil {
		return fmt.Errorf("bump session_version: %w", err)
	}
	return nil
}
