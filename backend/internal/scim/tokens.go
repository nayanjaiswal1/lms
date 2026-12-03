package scim

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	tokenPrefix = "mfscim_"
	// prefixShown is how much of a token is kept to identify it in the UI.
	prefixShown = len(tokenPrefix) + 4
	// lastUsedEvery throttles last_used_at writes so a busy IdP does not write per request.
	lastUsedEvery = time.Minute
)

// ErrInvalidToken covers an unknown, revoked or malformed bearer token and a token whose org is not active.
var ErrInvalidToken = errors.New("scim: invalid token")

// Principal is who a request authenticated as: one org's token.
type Principal struct {
	OrgID   string
	TokenID string
}

// TokenInfo describes the org's live token without revealing it.
type TokenInfo struct {
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// Tokens manages SCIM bearer tokens.
type Tokens struct{ pool *pgxpool.Pool }

// NewTokens builds the token store.
func NewTokens(pool *pgxpool.Pool) *Tokens { return &Tokens{pool: pool} }

func hashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("scim: generate token: %w", err)
	}
	return tokenPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// Issue revokes the org's live token (if any) and creates a new one in one
// transaction, so rotating never leaves two live tokens or none. The plaintext
// is returned once; only its hash is stored.
func (t *Tokens) Issue(ctx context.Context, orgID, actorID string) (string, TokenInfo, error) {
	tok, err := newToken()
	if err != nil {
		return "", TokenInfo{}, err
	}
	var info TokenInfo
	err = pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE scim_tokens SET revoked_at = now() WHERE org_id = $1 AND revoked_at IS NULL`, orgID); err != nil {
			return fmt.Errorf("revoke previous: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO scim_tokens (org_id, token_hash, token_prefix, created_by) VALUES ($1, $2, $3, $4)
			 RETURNING token_prefix, created_at, last_used_at`,
			orgID, hashToken(tok), tok[:prefixShown], actorID,
		).Scan(&info.Prefix, &info.CreatedAt, &info.LastUsedAt); err != nil {
			return fmt.Errorf("insert: %w", err)
		}
		return writeAudit(ctx, tx, orgID, &actorID, "scim.token.issued", "scim_token", nil, nil, map[string]any{"prefix": info.Prefix})
	})
	if err != nil {
		return "", TokenInfo{}, fmt.Errorf("scim: issue token: %w", err)
	}
	return tok, info, nil
}

// Revoke disables the org's live token. It reports whether there was one.
func (t *Tokens) Revoke(ctx context.Context, orgID, actorID string) (bool, error) {
	revoked := false
	err := pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		var prefix string
		err := tx.QueryRow(ctx,
			`UPDATE scim_tokens SET revoked_at = now() WHERE org_id = $1 AND revoked_at IS NULL RETURNING token_prefix`, orgID).Scan(&prefix)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("revoke: %w", err)
		}
		revoked = true
		return writeAudit(ctx, tx, orgID, &actorID, "scim.token.revoked", "scim_token", nil, map[string]any{"prefix": prefix}, nil)
	})
	if err != nil {
		return false, fmt.Errorf("scim: revoke token: %w", err)
	}
	return revoked, nil
}

// Current returns the org's live token metadata, or nil when none exists.
func (t *Tokens) Current(ctx context.Context, orgID string) (*TokenInfo, error) {
	var info TokenInfo
	err := t.pool.QueryRow(ctx,
		`SELECT token_prefix, created_at, last_used_at FROM scim_tokens WHERE org_id = $1 AND revoked_at IS NULL`, orgID,
	).Scan(&info.Prefix, &info.CreatedAt, &info.LastUsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scim: current token: %w", err)
	}
	return &info, nil
}

// Authenticate resolves a bearer token to its org. Revoked tokens and tokens of
// an org that is not active are rejected.
func (t *Tokens) Authenticate(ctx context.Context, tok string) (Principal, error) {
	if len(tok) < prefixShown || tok[:len(tokenPrefix)] != tokenPrefix {
		return Principal{}, ErrInvalidToken
	}
	var p Principal
	err := t.pool.QueryRow(ctx,
		`SELECT st.org_id, st.id FROM scim_tokens st JOIN organizations o ON o.id = st.org_id
		 WHERE st.token_hash = $1 AND st.revoked_at IS NULL AND o.status = 'active'`, hashToken(tok),
	).Scan(&p.OrgID, &p.TokenID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrInvalidToken
	}
	if err != nil {
		return Principal{}, fmt.Errorf("scim: authenticate: %w", err)
	}
	// Best effort: a failed stamp must not fail the request.
	_, _ = t.pool.Exec(context.WithoutCancel(ctx),
		`UPDATE scim_tokens SET last_used_at = now()
		 WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - $2::interval)`,
		p.TokenID, fmt.Sprintf("%d seconds", int(lastUsedEvery.Seconds())))
	return p, nil
}
