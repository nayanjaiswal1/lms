package auth

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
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
		return h.createSessionFamily(ctx, newSession{
			UserID: user, TokenHash: hash, FamilyID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour),
		})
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
