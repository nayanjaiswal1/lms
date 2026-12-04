package auth

import (
	"context"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is satisfied by *pgxpool.Pool and pgx.Tx.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// QueueVerificationEmail issues a fresh email_verify row for userID (link token
// plus 6-digit code, superseding any older one) and queues the email carrying
// both. q is the pool or the caller's open transaction; pass a transaction, so
// the supersede, the new row and the job commit together. Neither credential is
// returned: they only travel by email.
func QueueVerificationEmail(ctx context.Context, q Execer, ttl time.Duration, userID, email string) error {
	token, code, err := issueEmailVerification(ctx, q, userID, ttl)
	if err != nil {
		return err
	}
	return enqueueEmailJob(ctx, q, "auth_verify", email,
		map[string]any{"token": token, "code": code}, "auth_verify:"+authtoken.Hash(token))
}
