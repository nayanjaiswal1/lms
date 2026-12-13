package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"
)

func TestResetPasswordTokenIsSingleUseUnderConcurrency(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	uid := seedAccount(t, pool, "reset-race")

	raw, hash := authtoken.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, expires_at) VALUES ('password_reset', $1, $2, $3)`,
		hash, uid, time.Now().Add(time.Hour),
	); err != nil {
		t.Fatal(err)
	}

	const attempts = 4
	codes := make([]int, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := fmt.Sprintf(`{"token":%q,"new_password":"Race-Proof-Passphrase-%d"}`, raw, i)
			req := httptest.NewRequest(http.MethodPost, "/api/auth/reset-password", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.HandleResetPassword(rec, req)
			codes[i] = rec.Code
		}()
	}
	wg.Wait()

	ok := 0
	for _, c := range codes {
		switch c {
		case http.StatusOK:
			ok++
		case http.StatusBadRequest:
		default:
			t.Fatalf("unexpected status %d in %v", c, codes)
		}
	}
	if ok != 1 {
		t.Fatalf("want exactly one successful reset, got %d (%v)", ok, codes)
	}
}
