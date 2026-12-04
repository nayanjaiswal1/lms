package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/session"
)

// runWhileBlocked holds the queries in an open transaction, starts fn, and
// commits only once fn is waiting on one of its row locks. That pins the
// interleaving instead of hoping goroutines collide.
func runWhileBlocked(t *testing.T, pool *pgxpool.Pool, familyID string, queries []string, fn func()) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, q := range queries {
		if _, err := tx.Exec(ctx, q, familyID); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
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
			t.Fatal("never waited for the open transaction")
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	<-done
}

// inFlightRefresh is a rotation that has not committed: the live token is
// consumed and its successor inserted.
var inFlightRefresh = []string{
	`UPDATE refresh_tokens SET rotated_at = now(), revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL`,
	`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id)
	 SELECT user_id, 'successor-' || family_id, expires_at, family_id FROM refresh_tokens WHERE family_id = $1 LIMIT 1`,
}

// No revoke path may leave the successor of an in-flight refresh alive.
func TestRevokeDuringRefresh(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()

	const device = "race-device"
	paths := map[string]func(user, family, raw string){
		"sign out one session": func(user, family, _ string) {
			h.HandleSessionRevoke(httptest.NewRecorder(), sessionReq(t, http.MethodDelete, family, user, ""))
		},
		"logout": func(_, _, raw string) {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
			req.AddCookie(&http.Cookie{Name: "refresh_token", Value: raw})
			h.HandleLogout(httptest.NewRecorder(), req)
		},
		"sign out everywhere": func(user, _, _ string) {
			if err := revokeAllSessions(ctx, pool, user); err != nil {
				t.Error(err)
			}
		},
		"password change": func(user, _, _ string) {
			if _, err := h.applyPasswordChange(ctx, user, "hash"); err != nil {
				t.Error(err)
			}
		},
		"admin lock (RevokeUserSessions)": func(user, _, _ string) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if err := session.RevokeUserSessions(ctx, tx, user); err != nil {
				t.Error(err)
				return
			}
			if err := tx.Commit(ctx); err != nil {
				t.Error(err)
			}
		},
		"replayed token": func(_, family, _ string) {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/refresh", nil)
			req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "stolen-" + family})
			h.HandleRefresh(httptest.NewRecorder(), req)
		},
		"remove account from browser": func(user, family, _ string) {
			if _, err := h.linkDevice(ctx, authtoken.Hash(device+family), user, family); err != nil {
				t.Error(err)
				return
			}
			req := sessionReq(t, http.MethodDelete, "", "someone-else", "")
			chi.RouteContext(req.Context()).URLParams.Add("user_id", user)
			req.AddCookie(&http.Cookie{Name: deviceCookie, Value: device + family})
			h.HandleAccountRemove(httptest.NewRecorder(), req)
		},
	}
	for name, revoke := range paths {
		t.Run(name, func(t *testing.T) {
			user := seedAccount(t, pool, "race-"+uuid.NewString())
			family, raw := seedSession(t, pool, user, "laptop")
			// A parent rotated long ago: presenting it again is token reuse.
			if _, err := pool.Exec(ctx,
				`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, rotated_at, revoked_at)
				 VALUES ($1, $2, now() + interval '1 day', $3, now() - interval '1 hour', now() - interval '1 hour')`,
				user, authtoken.Hash("stolen-"+family), family); err != nil {
				t.Fatal(err)
			}
			runWhileBlocked(t, pool, family, inFlightRefresh, func() { revoke(user, family, raw) })
			if got := liveTokens(t, pool, family); got != 0 {
				t.Fatalf("live tokens after revoke = %d, want 0", got)
			}
		})
	}
}

// An account switch rotates inside the target's family, so it must not revive
// one that is being revoked.
func TestAccountSwitchDuringRevoke(t *testing.T) {
	h, pool := accountsHandler(t)
	user := seedAccount(t, pool, "switch-race")
	family, _ := seedSession(t, pool, user, "laptop")
	if _, err := h.linkDevice(context.Background(), authtoken.Hash("switch-device"), user, family); err != nil {
		t.Fatal(err)
	}
	var code int
	runWhileBlocked(t, pool, family,
		[]string{`UPDATE refresh_tokens SET revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL`},
		func() { code = switchReq(t, h, "someone-else", user, "switch-device").Code })
	if got := liveTokens(t, pool, family); got != 0 || code != http.StatusNotFound {
		t.Fatalf("switch during revoke: status %d, live tokens %d; want 404 and 0", code, got)
	}
}
