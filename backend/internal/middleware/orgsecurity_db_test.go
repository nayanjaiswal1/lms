package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

// TestRequireOrgSecurity: each policy is enforced against the org the token is
// scoped to, so one user in a strict org and an open org is blocked in the first
// and free in the second.
func TestRequireOrgSecurity(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	rdb := testredis.New(t)
	cache := session.NewCache(rdb, pool)
	store := orgpolicy.NewStore(pool, rdb)
	mw := RequireOrgSecurity(store, cache, pool)

	var strict, open, user string
	for slug, dst := range map[string]*string{"sec-strict": &strict, "sec-open": &open} {
		if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, status) VALUES ($1, $1, 'active') RETURNING id`, slug).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, email_verified) VALUES ($1, 'sec', true) RETURNING id`,
		"sec@"+testdomain.Domain).Scan(&user); err != nil {
		t.Fatal(err)
	}

	setPolicy := func(p orgpolicy.Policy) {
		t.Helper()
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := orgpolicy.Save(ctx, tx, strict, p); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		store.Invalidate(ctx, strict)
	}
	newFamily := func(age time.Duration) string {
		fam := uuid.NewString()
		if _, err := pool.Exec(ctx,
			`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, created_at)
			 VALUES ($1, $2, now() + interval '1 day', $3, now() - $4::interval)`,
			user, uuid.NewString(), fam, age.String()); err != nil {
			t.Fatal(err)
		}
		return fam
	}

	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	send := func(orgID, family, ip, path string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = ip + ":1234"
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: user, OrgID: orgID, SessionID: family}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var body struct{ Code string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body.Code
	}
	expect := func(name string, code int, errCode string, gotCode int, gotErr string) {
		t.Helper()
		if gotCode != code || gotErr != errCode {
			t.Errorf("%s: got %d %q, want %d %q", name, gotCode, gotErr, code, errCode)
		}
	}

	// IP allowlist.
	fam := newFamily(time.Minute)
	setPolicy(orgpolicy.Policy{IPAllowlist: []string{"10.0.0.0/8"}})
	c, e := send(strict, fam, "10.1.1.1", "/api/courses")
	expect("inside allowlist", 200, "", c, e)
	c, e = send(strict, fam, "198.51.100.4", "/api/courses")
	expect("outside allowlist", 403, orgpolicy.CodeIPBlocked, c, e)
	c, e = send(strict, fam, "198.51.100.4", "/api/orgs/switch")
	expect("switch stays reachable when blocked", 200, "", c, e)
	// Org switching: the same user from the same address is free in the open org.
	c, e = send(open, fam, "198.51.100.4", "/api/courses")
	expect("other org unaffected", 200, "", c, e)

	// Required MFA: enforced after the grace period, exempt paths stay open.
	setPolicy(orgpolicy.Policy{RequireMFA: true, MFAGraceDays: 7})
	c, e = send(strict, fam, "10.1.1.1", "/api/courses")
	expect("inside grace", 200, "", c, e)
	if _, err := pool.Exec(ctx, `UPDATE org_auth_config SET mfa_required_since = now() - interval '8 days' WHERE org_id = $1`, strict); err != nil {
		t.Fatal(err)
	}
	store.Invalidate(ctx, strict)
	c, e = send(strict, fam, "10.1.1.1", "/api/courses")
	expect("past grace without MFA", 403, orgpolicy.CodeMFARequired, c, e)
	c, e = send(strict, fam, "10.1.1.1", "/api/auth/mfa/setup")
	expect("MFA setup reachable", 200, "", c, e)
	c, e = send(open, fam, "10.1.1.1", "/api/courses")
	expect("other org does not require MFA", 200, "", c, e)
	if _, err := pool.Exec(ctx, `INSERT INTO user_mfa (user_id, secret_enc, enabled_at) VALUES ($1, '\x00', now())`, user); err != nil {
		t.Fatal(err)
	}
	c, e = send(strict, fam, "10.1.1.1", "/api/courses")
	expect("past grace with MFA", 200, "", c, e)

	// Session lifetime ends the session itself.
	setPolicy(orgpolicy.Policy{SessionMaxMin: ptrInt(60)})
	old := newFamily(2 * time.Hour)
	c, e = send(strict, old, "10.1.1.1", "/api/courses")
	expect("past max lifetime", 401, orgpolicy.CodeSessionExpired, c, e)
	var revoked bool
	if err := pool.QueryRow(ctx, `SELECT bool_and(revoked_at IS NOT NULL) FROM refresh_tokens WHERE family_id = $1`, old).Scan(&revoked); err != nil || !revoked {
		t.Errorf("expired session not revoked: %v %v", revoked, err)
	}
	c, e = send(open, newFamily(2*time.Hour), "10.1.1.1", "/api/courses")
	expect("other org has no lifetime limit", 200, "", c, e)

	// Idle timeout.
	setPolicy(orgpolicy.Policy{SessionIdleMin: ptrInt(30)})
	idle := newFamily(time.Hour)
	c, e = send(strict, idle, "10.1.1.1", "/api/courses")
	expect("first request starts the idle clock", 200, "", c, e)
	if err := rdb.Set(ctx, "orgpol:seen:"+idle, time.Now().Add(-time.Hour).Unix(), 0).Err(); err != nil {
		t.Fatal(err)
	}
	c, e = send(strict, idle, "10.1.1.1", "/api/courses")
	expect("idle too long", 401, orgpolicy.CodeSessionExpired, c, e)

	// A view-as session is not bound by the viewed org's allowlist.
	setPolicy(orgpolicy.Policy{IPAllowlist: []string{"10.0.0.0/8"}})
	req := httptest.NewRequest(http.MethodGet, "/api/courses", nil)
	req.RemoteAddr = "198.51.100.4:1"
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: user, OrgID: strict, ViewAs: &auth.ViewAs{}}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("view-as blocked by org policy: %d", rec.Code)
	}
}

func ptrInt(v int) *int { return &v }
