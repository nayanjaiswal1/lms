package auth

import (
	"context"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func QueueVerificationEmail(ctx context.Context, q Execer, ttl time.Duration, userID, email string) error {
	token, code, err := issueEmailVerification(ctx, q, userID, ttl)
	if err != nil {
		return err
	}
	return enqueueEmailJob(ctx, q, "auth_verify", email,
		map[string]any{"token": token, "code": code}, "auth_verify:"+authtoken.Hash(token))
}
