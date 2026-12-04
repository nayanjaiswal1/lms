package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func accountsHandler(t *testing.T) (*Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	cfg := &config.Config{
		JWTSecret:       "accounts-test-jwt-secret",
		CookieSecret:    "accounts-test-cookie-secret",
		AccessTokenTTL:  time.Minute,
		RefreshTokenTTL: time.Hour,
		DefaultOrgID:    "00000000-0000-0000-0000-000000000001",
	}
	return &Handler{cfg: cfg, pool: pool, cache: offlineCache(pool)}, pool
}

// offlineCache is a session cache whose Redis is unreachable, so every check
// takes its PostgreSQL fallback.
func offlineCache(pool *pgxpool.Pool) *session.Cache {
	return session.NewCache(redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1}), pool)
}

func seedAccount(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		name+"@"+testdomain.Domain, name,
	).Scan(&id); err != nil {
		t.Fatalf("seed user %s: %v", name, err)
	}
	return id
}

func switchReq(t *testing.T, h *Handler, from, to, device string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/accounts/switch",
		strings.NewReader(fmt.Sprintf(`{"user_id":%q}`, to)))
	req.Header.Set("Content-Type", "application/json")
	if device != "" {
		req.AddCookie(&http.Cookie{Name: deviceCookie, Value: device})
	}
	rec := httptest.NewRecorder()
	h.HandleAccountSwitch(rec, req.WithContext(SetClaims(req.Context(), &Claims{UserID: from})))
	return rec
}

// assertAccessCookieSession checks that the minted access token names its
// session, without which revoking the session would not end the token.
func assertAccessCookieSession(t *testing.T, h *Handler, rec *httptest.ResponseRecorder, familyID string) {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name != "access_token" {
			continue
		}
		claims, err := ParseToken(h.cfg, c.Value)
		if err != nil || claims.SessionID != familyID {
			t.Fatalf("access token session id = %v (err %v), want %s", claims, err, familyID)
		}
		return
	}
	t.Fatal("no access_token cookie")
}

func liveTokens(t *testing.T, pool *pgxpool.Pool, familyID string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM refresh_tokens WHERE family_id = $1 AND revoked_at IS NULL`, familyID,
	).Scan(&n); err != nil {
		t.Fatalf("count live tokens: %v", err)
	}
	return n
}

func TestAccountSwitch(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	a := seedAccount(t, pool, "acct-a")
	b := seedAccount(t, pool, "acct-b")
	stranger := seedAccount(t, pool, "acct-stranger")
	famA, _ := seedSession(t, pool, a, "laptop")
	famB, oldB := seedSession(t, pool, b, "laptop")
	seedSession(t, pool, stranger, "laptop")

	const device = "device-one"
	for _, l := range []struct{ user, fam string }{{a, famA}, {b, famB}} {
		if _, err := h.linkDevice(ctx, authtoken.Hash(device), l.user, l.fam); err != nil {
			t.Fatalf("link: %v", err)
		}
	}

	t.Run("switch mints in the target family and keeps the previous account's", func(t *testing.T) {
		rec := switchReq(t, h, a, b, device)
		if rec.Code != http.StatusOK {
			t.Fatalf("switch = %d: %s", rec.Code, rec.Body)
		}
		var body struct {
			Data sessionBody `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Data.User.ID != b {
			t.Fatalf("response user = %+v err %v, want %s", body.Data.User, err, b)
		}
		var minted bool
		for _, c := range rec.Result().Cookies() {
			minted = minted || (c.Name == "refresh_token" && c.Value != oldB)
		}
		if !minted {
			t.Fatal("no new refresh_token cookie")
		}
		assertAccessCookieSession(t, h, rec, famB)
		if got := liveTokens(t, pool, famB); got != 1 {
			t.Fatalf("target family live tokens = %d, want 1 (old revoked, new minted)", got)
		}
		if got := liveTokens(t, pool, famA); got != 1 {
			t.Fatalf("previous family live tokens = %d, want 1 (untouched)", got)
		}
	})

	t.Run("an account not linked to this device is rejected", func(t *testing.T) {
		if rec := switchReq(t, h, a, stranger, device); rec.Code != http.StatusNotFound {
			t.Fatalf("unlinked account = %d, want 404", rec.Code)
		}
	})

	t.Run("another device cannot switch to a linked account", func(t *testing.T) {
		if rec := switchReq(t, h, a, b, "device-two"); rec.Code != http.StatusNotFound {
			t.Fatalf("foreign device = %d, want 404", rec.Code)
		}
		if rec := switchReq(t, h, a, b, ""); rec.Code != http.StatusNotFound {
			t.Fatalf("no device cookie = %d, want 404", rec.Code)
		}
	})

	t.Run("a revoked session is rejected", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE family_id = $1`, famB); err != nil {
			t.Fatal(err)
		}
		if rec := switchReq(t, h, a, b, device); rec.Code != http.StatusNotFound {
			t.Fatalf("revoked family = %d, want 404", rec.Code)
		}
	})

	t.Run("a suspended account is rejected", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE users SET status = $2 WHERE id = $1`, b, StatusSuspended); err != nil {
			t.Fatal(err)
		}
		if rec := switchReq(t, h, b, a, device); rec.Code != http.StatusOK {
			t.Fatalf("switch to active account = %d, want 200", rec.Code)
		}
		if rec := switchReq(t, h, a, b, device); rec.Code != http.StatusForbidden {
			t.Fatalf("suspended = %d, want 403", rec.Code)
		}
	})
}

func TestLinkDeviceKeepsOneLinkPerUserAndCapsTheList(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	device := authtoken.Hash("cap-device")

	var users []string
	for i := 0; i <= MaxDeviceAccounts; i++ {
		id := seedAccount(t, pool, fmt.Sprintf("cap-%d", i))
		fam, _ := seedSession(t, pool, id, "laptop")
		if inserted, err := h.linkDevice(ctx, device, id, fam); err != nil || !inserted {
			t.Fatalf("link %d: inserted=%v err=%v", i, inserted, err)
		}
		users = append(users, id)
		// last_used_at must differ so the eviction order is deterministic.
		if _, err := pool.Exec(ctx,
			`UPDATE device_accounts SET last_used_at = now() + make_interval(secs => $3)
			 WHERE device_hash = $1 AND user_id = $2`, device, id, i); err != nil {
			t.Fatal(err)
		}
	}

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM device_accounts WHERE device_hash = $1`, device).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != MaxDeviceAccounts {
		t.Fatalf("links = %d, want cap %d", n, MaxDeviceAccounts)
	}
	var oldestLinked bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM device_accounts WHERE device_hash = $1 AND user_id = $2)`,
		device, users[0]).Scan(&oldestLinked); err != nil || oldestLinked {
		t.Fatalf("least recently used account still linked (err %v)", err)
	}

	newest := users[len(users)-1]
	fam, _ := seedSession(t, pool, newest, "phone")
	if inserted, err := h.linkDevice(ctx, device, newest, fam); err != nil || inserted {
		t.Fatalf("relink: inserted=%v err=%v, want an update of the existing link", inserted, err)
	}
	var links int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM device_accounts WHERE device_hash = $1 AND user_id = $2`, device, newest,
	).Scan(&links); err != nil || links != 1 {
		t.Fatalf("links for user = %d err %v, want 1", links, err)
	}
}

func TestLogoutAllDropsDeviceLinks(t *testing.T) {
	h, pool := accountsHandler(t)
	ctx := context.Background()
	user := seedAccount(t, pool, "logout-all")
	fam, _ := seedSession(t, pool, user, "laptop")
	if _, err := h.linkDevice(ctx, authtoken.Hash("d"), user, fam); err != nil {
		t.Fatal(err)
	}
	if err := revokeAllSessions(ctx, pool, user); err != nil {
		t.Fatalf("revokeAllSessions: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM device_accounts WHERE user_id = $1`, user).Scan(&n); err != nil || n != 0 {
		t.Fatalf("links after logout-all = %d err %v, want 0", n, err)
	}
}
