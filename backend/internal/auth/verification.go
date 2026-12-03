package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is satisfied by *pgxpool.Pool and pgx.Tx.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// QueueVerificationEmail issues a fresh email_verify token for userID and
// queues the email carrying it. q is the pool or the caller's open transaction,
// so a caller can commit the token, the job and its own audit row together.
// The token is never returned: it only travels by email.
func QueueVerificationEmail(ctx context.Context, q Execer, ttl time.Duration, userID, email string) error {
	token, hash, err := CreateRefreshToken()
	if err != nil {
		return fmt.Errorf("auth: verification token: %w", err)
	}
	if _, err := q.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, expires_at)
		 VALUES ('email_verify', $1, $2, $3)`,
		hash, userID, time.Now().Add(ttl),
	); err != nil {
		return fmt.Errorf("auth: insert verification token: %w", err)
	}
	return enqueueEmailJob(ctx, q, "auth_verify", email, token, "auth_verify:"+hash)
}
