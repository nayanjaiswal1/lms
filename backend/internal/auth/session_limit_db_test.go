package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSessionLimit(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	user := seedAccount(t, pool, "session-limit")

	signIn := func() error {
		_, hash, err := CreateRefreshToken()
		if err != nil {
			return err
		}
		_, err = h.createSessionFamily(ctx, newSession{
			UserID: user, TokenHash: hash, FamilyID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour),
		})
		return err
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// liveAfter signs in n times at once and returns the live family count.
	liveAfter := func(n int) (live int) {
		t.Helper()
		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				if err := signIn(); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if err := pool.QueryRow(ctx,
			`SELECT count(DISTINCT family_id) FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL`, user,
		).Scan(&live); err != nil {
			t.Fatal(err)
		}
		return live
	}

	exec(`UPDATE plan_limits SET numeric_value = 3 WHERE tier_id = 'individual_free' AND feature_key = $1`, LoginSessionsQuotaKey)
	if got := liveAfter(8); got != 3 {
		t.Fatalf("plan limit with concurrent sign-ins: live = %d, want 3", got)
	}
	exec(`UPDATE users SET max_sessions = 5 WHERE id = $1`, user)
	if got := liveAfter(4); got != 5 {
		t.Fatalf("override above plan: live = %d, want 5", got)
	}
	exec(`UPDATE users SET max_sessions = 1 WHERE id = $1`, user)
	if got := liveAfter(1); got != 1 {
		t.Fatalf("lowered override: live = %d, want 1", got)
	}
	exec(`UPDATE users SET max_sessions = NULL WHERE id = $1`, user)
	exec(`DELETE FROM plan_limits WHERE feature_key = $1`, LoginSessionsQuotaKey)
	if got := liveAfter(4); got != DefaultLoginSessions {
		t.Fatalf("no plan row: live = %d, want %d", got, DefaultLoginSessions)
	}
}

// A sign-in that goes over the limit ends the evicted session's access token and
// warns the owner once; a sign-in that evicts nothing sends nothing.
func TestSignInOverLimitEndsAndReportsTheEvictedSession(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	user := seedAccount(t, pool, "session-evict")
	if _, err := pool.Exec(ctx, `UPDATE users SET max_sessions = 2 WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	email := "session-evict@" + testdomain.Domain

	signIn := func() *Claims {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		if _, ok := h.mintSession(rec, req, sessionSubject{ID: user, Email: email, SessionVersion: 1}, "password", "test", "failed", nil); !ok {
			t.Fatalf("sign in: %d %s", rec.Code, rec.Body)
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == "access_token" {
				claims, err := ParseToken(h.cfg, c.Value)
				if err != nil {
					t.Fatal(err)
				}
				return claims
			}
		}
		t.Fatal("no access_token cookie")
		return nil
	}
	warnings := func() (emails, events int) {
		t.Helper()
		if err := pool.QueryRow(ctx,
			`SELECT (SELECT count(*) FROM jobs WHERE handler = $1 AND payload->>'type' = $2 AND payload->>'to' = $3),
			        (SELECT count(*) FROM auth_events WHERE user_id = $4 AND event = $5)`,
			emailSendHandler, emailTypeSessionEvicted, email, user, authevents.SessionEvicted,
		).Scan(&emails, &events); err != nil {
			t.Fatal(err)
		}
		return emails, events
	}
	check := func(c *Claims) error {
		return h.cache.CheckSession(ctx, c.ID, c.UserID, c.SessionID, c.SessionVersion)
	}

	first, second := signIn(), signIn()
	if emails, events := warnings(); emails != 0 || events != 0 {
		t.Fatalf("within the limit: emails=%d events=%d, want none", emails, events)
	}
	if err := check(first); err != nil {
		t.Fatalf("session within the limit: %v", err)
	}

	third := signIn()
	if emails, events := warnings(); emails != 1 || events != 1 {
		t.Fatalf("over the limit: emails=%d events=%d, want one of each", emails, events)
	}
	if err := check(first); err == nil {
		t.Fatal("evicted session's access token is still accepted")
	}
	for _, kept := range []*Claims{second, third} {
		if err := check(kept); err != nil {
			t.Fatalf("kept session's access token rejected: %v", err)
		}
	}
}

// A session being refreshed while a sign-in evicts it must not survive through
// the replacement token the refresh inserts.
func TestSessionLimitEvictsRefreshingSession(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	user := seedAccount(t, pool, "session-refresh-race")
	family, _ := seedSession(t, pool, user, "old-laptop")
	if _, err := pool.Exec(ctx, `UPDATE users SET max_sessions = 1 WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}

	var signInErr error
	runWhileBlocked(t, pool, family, inFlightRefresh, func() {
		_, signInErr = h.createSessionFamily(ctx, newSession{
			UserID: user, TokenHash: "newcomer", FamilyID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour),
		})
	})
	if signInErr != nil {
		t.Fatal(signInErr)
	}
	if got := liveTokens(t, pool, family); got != 0 {
		t.Fatalf("evicted family has %d live tokens, want 0", got)
	}
}
