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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Email-verification one-time code.
//
// The verification email carries both a link (high-entropy token, one tap) and
// a 6-digit code (type it on another device). Both live on the same
// auth_tokens row, so verifying by either one consumes the other: the row is
// the single source of truth and there is exactly one way to flip
// users.email_verified.
//
// A 6-digit code has ~20 bits of entropy, so unlike the link it must not be
// guessable by brute force. Three limits bound that: a short lifetime
// (verifyCodeTTL, independent of the longer link TTL), a hard cap on wrong
// guesses per row (maxVerifyCodeAttempts, burned atomically before the
// compare so parallel guesses cannot race past it), and the per-account rate
// limit on the endpoint.
const (
	verifyCodeDigits      = 6
	verifyCodeTTL         = 30 * time.Minute
	maxVerifyCodeAttempts = 5
)

// newVerifyCode returns a uniformly random zero-padded 6-digit code.
func newVerifyCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("auth: generate verification code: %w", err)
	}
	return fmt.Sprintf("%0*d", verifyCodeDigits, n.Int64()), nil
}

// verifyCodeHash binds the code to its row's token hash, so a stolen hash
// from one row is useless against another and the table never stores a
// plaintext code.
func verifyCodeHash(tokenHash, code string) string {
	return HashToken("verify-code:" + tokenHash + ":" + code)
}

// execer is the subset of pgx.Tx / pgxpool.Pool that issueEmailVerification needs.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// rowQuerier is the subset of pgxpool.Pool that checkVerifyCode needs.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// issueEmailVerification supersedes any outstanding verification rows for the
// user and inserts a fresh one carrying both the link token and the code. It
// returns the raw token and code to email. Superseding keeps one live code per
// user, which is what makes the per-row attempt cap a per-account cap.
func issueEmailVerification(ctx context.Context, db execer, userID string, linkTTL time.Duration) (token, code string, err error) {
	token, tokenHash, err := CreateRefreshToken()
	if err != nil {
		return "", "", err
	}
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

// checkVerifyCode burns one attempt on the live verification row for email and
// reports whether code matches, returning the row and user ids on a match.
// Every failure (unknown email, no live row, locked row, expired code, wrong
// code) is the same (ok=false, nil), so the endpoint cannot be used to probe
// which addresses are registered. Pass the pool, not a transaction: the burn
// must commit even when the guess is wrong, or the cap would never trip.
func checkVerifyCode(ctx context.Context, db rowQuerier, email, code string) (evID, userID string, ok bool, err error) {
	// The increment is the guard: it only matches while attempts < max and the
	// code window is open, and it is atomic, so N parallel guesses spend N
	// attempts rather than all reading the same counter.
	var tokenHash, codeHash string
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
		RETURNING t.id, t.user_id, t.token_hash, t.payload->>'code_hash'`,
		email, maxVerifyCodeAttempts,
	).Scan(&evID, &userID, &tokenHash, &codeHash)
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
	return evID, userID, true, nil
}
