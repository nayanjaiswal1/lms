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

	refresh, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = refresh.Rollback(ctx) }()
	for _, q := range []string{
		`UPDATE refresh_tokens SET rotated_at = now(), revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL`,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id)
		 SELECT user_id, 'successor', expires_at, family_id FROM refresh_tokens WHERE family_id = $1`,
	} {
		if _, err := refresh.Exec(ctx, q, family); err != nil {
			t.Fatal(err)
		}
	}

	done := make(chan error, 1)
	go func() {
		done <- h.createSessionFamily(ctx, newSession{
			UserID: user, TokenHash: "newcomer", FamilyID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour),
		})
	}()
	// Commit only once the sign-in is blocked on the refresh's row lock.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var blocked bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')`,
		).Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sign-in never waited for the in-flight refresh")
		}
	}
	if err := refresh.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := liveTokens(t, pool, family); got != 0 {
		t.Fatalf("evicted family has %d live tokens, want 0", got)
	}
}
