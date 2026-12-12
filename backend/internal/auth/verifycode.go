package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/jackc/pgx/v5"
)

const (
	verifyCodeDigits      = 6
	verifyCodeTTL         = 30 * time.Minute
	maxVerifyCodeAttempts = 5
)

func newVerifyCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("auth: generate verification code: %w", err)
	}
	return fmt.Sprintf("%0*d", verifyCodeDigits, n.Int64()), nil
}

func verifyCodeHash(tokenHash, code string) string {
	return authtoken.Hash("verify-code:" + tokenHash + ":" + code)
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func consumeAuthToken(ctx context.Context, db rowQuerier, purpose, tokenHash string) (userID string, payload []byte, err error) {
	err = db.QueryRow(ctx,
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = $1 AND token_hash = $2 AND consumed_at IS NULL AND expires_at > now()
		 RETURNING user_id, payload`,
		purpose, tokenHash,
	).Scan(&userID, &payload)
	if err != nil {
		return "", nil, fmt.Errorf("auth: consume %s token: %w", purpose, err)
	}
	return userID, payload, nil
}

func issueEmailVerification(ctx context.Context, db Execer, userID string, linkTTL time.Duration) (token, code string, err error) {
	token, tokenHash := authtoken.New()
	code, err = newVerifyCode()
	if err != nil {
		return "", "", err
	}
	payload, err := json.Marshal(map[string]any{
		"code_hash": verifyCodeHash(tokenHash, code),
		"code_exp":  time.Now().Add(verifyCodeTTL).Unix(),
		"attempts":  0,
	})
	if err != nil {
		return "", "", fmt.Errorf("auth: marshal verification payload: %w", err)
	}
	if _, err := db.Exec(ctx,
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'email_verify' AND user_id = $1 AND consumed_at IS NULL`,
		userID,
	); err != nil {
		return "", "", fmt.Errorf("auth: supersede verification tokens: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, expires_at, payload)
		 VALUES ('email_verify', $1, $2, $3, $4)`,
		tokenHash, userID, time.Now().Add(linkTTL), payload,
	); err != nil {
		return "", "", fmt.Errorf("auth: insert verification token: %w", err)
	}
	return token, code, nil
}

func checkVerifyCode(ctx context.Context, db rowQuerier, email, code string) (tokenHash, userID string, ok bool, err error) {
	var codeHash string
	err = db.QueryRow(ctx,
		`UPDATE auth_tokens t
		    SET payload = jsonb_set(t.payload, '{attempts}',
		                            to_jsonb(COALESCE((t.payload->>'attempts')::int, 0) + 1))
		   FROM users u
		  WHERE u.id = t.user_id AND u.email = $1
		    AND t.purpose = 'email_verify'
		    AND t.consumed_at IS NULL AND t.expires_at > now()
		    AND t.payload ? 'code_hash'
		    AND COALESCE((t.payload->>'code_exp')::bigint, 0) > extract(epoch FROM now())
		    AND COALESCE((t.payload->>'attempts')::int, 0) < $2
		RETURNING t.user_id, t.token_hash, t.payload->>'code_hash'`,
		email, maxVerifyCodeAttempts,
	).Scan(&userID, &tokenHash, &codeHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("auth: burn verification attempt: %w", err)
	}
	want := []byte(verifyCodeHash(tokenHash, code))
	if subtle.ConstantTimeCompare(want, []byte(codeHash)) != 1 {
		return "", "", false, nil
	}
	return tokenHash, userID, true, nil
}
