package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSocialExchangeRequiresBrowserNonce(t *testing.T) {
	pool := testdb.New(t)
	h := &Handler{pool: pool}
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('nonce@`+testdomain.Domain+`', 'U') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, payload, expires_at)
		 VALUES ('oauth_exchange', $1, $2, $3::jsonb, $4)`,
		authtoken.Hash("tok"), userID,
		`{"onboarding_completed":true,"nonce_hash":"`+authtoken.Hash("right")+`"}`,
		time.Now().Add(time.Minute),
	); err != nil {
		t.Fatalf("seed exchange token: %v", err)
	}

	for name, body := range map[string]string{
		"wrong nonce":   `{"token":"tok","nonce":"attacker"}`,
		"missing nonce": `{"token":"tok"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/social/exchange", strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.HandleSocialExchange(rec, req)
		if rec.Code != http.StatusUnauthorized && rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 401/400: %s", name, rec.Code, rec.Body)
		}
	}
}

func TestSocialExchangeTokenIsSingleUse(t *testing.T) {
	pool := testdb.New(t)
	h := &Handler{pool: pool}
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ('replay@`+testdomain.Domain+`', 'U') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, payload, expires_at)
		 VALUES ('oauth_exchange', $1, $2, $3::jsonb, $4)`,
		authtoken.Hash("once"), userID,
		`{"onboarding_completed":true,"nonce_hash":"`+authtoken.Hash("right")+`"}`,
		time.Now().Add(time.Minute),
	); err != nil {
		t.Fatalf("seed exchange token: %v", err)
	}

	exchange := func(body string) int {
		rec := httptest.NewRecorder()
		h.HandleSocialExchange(rec, httptest.NewRequest(http.MethodPost, "/api/auth/social/exchange", strings.NewReader(body)))
		return rec.Code
	}
	if code := exchange(`{"token":"once","nonce":"stolen"}`); code != http.StatusUnauthorized {
		t.Fatalf("first use with a wrong nonce: status %d, want 401", code)
	}
	if code := exchange(`{"token":"once","nonce":"right"}`); code != http.StatusUnauthorized {
		t.Fatalf("replayed token: status %d, want 401", code)
	}
}
