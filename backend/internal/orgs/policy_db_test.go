package orgs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/testredis"
)

func (f *crFixture) doFrom(t *testing.T, ip, userID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":4000"
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID, OrgID: f.orgID}))
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func errCode(rec *httptest.ResponseRecorder) string {
	var b struct{ Code string }
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	return b.Code
}

// TestAuthPolicy_SaveRules: the lock-out guard, the MFA grace clock and the
// audit trail of saving an org's security policy.
func TestAuthPolicy_SaveRules(t *testing.T) {
	f := newCRFixture(t)
	ctx := context.Background()
	path := "/api/orgs/" + f.orgID + "/auth-policy"
	const myIP = "192.0.2.10"

	put := func(body string) *httptest.ResponseRecorder {
		return f.doFrom(t, myIP, f.owner, http.MethodPut, path, body)
	}
	since := func() (s *string) {
		_ = f.pool.QueryRow(ctx, `SELECT mfa_required_since::text FROM org_auth_config WHERE org_id = $1`, f.orgID).Scan(&s)
		return s
	}

	// An allowlist that excludes the admin needs confirmation, and saves nothing until given.
	rec := put(`{"ip_allowlist":["10.0.0.0/8"]}`)
	if rec.Code != http.StatusConflict || errCode(rec) != codeIPLockout {
		t.Fatalf("lockout: got %d %s, want 409 %s", rec.Code, rec.Body, codeIPLockout)
	}
	if p, _ := orgpolicy.LoadFrom(ctx, f.pool, f.orgID); len(p.IPAllowlist) != 0 {
		t.Fatalf("unconfirmed allowlist was saved: %v", p.IPAllowlist)
	}
	if rec = put(`{"ip_allowlist":["10.0.0.0/8"],"confirm_lockout":true}`); rec.Code != http.StatusOK {
		t.Fatalf("confirmed lockout: %d %s", rec.Code, rec.Body)
	}
	if rec = put(`{"ip_allowlist":["192.0.2.0/24"]}`); rec.Code != http.StatusOK {
		t.Fatalf("allowlist containing the admin needs no confirmation: %d %s", rec.Code, rec.Body)
	}
	if rec = put(`{"ip_allowlist":["not-an-ip"]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("invalid CIDR: got %d, want 422", rec.Code)
	}

	// The grace clock starts when MFA is switched on, survives a grace edit, and resets when it is switched off.
	put(`{"require_mfa":true,"mfa_grace_days":7}`)
	first := since()
	if first == nil {
		t.Fatal("mfa_required_since not stamped when MFA was required")
	}
	put(`{"require_mfa":true,"mfa_grace_days":14}`)
	if again := since(); again == nil || *again != *first {
		t.Errorf("editing the grace period restarted the clock: %v -> %v", *first, again)
	}
	put(`{"require_mfa":false}`)
	if since() != nil {
		t.Error("mfa_required_since not cleared when MFA requirement was removed")
	}

	var audits int
	_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action = $2`, f.orgID, auditPolicyUpdated).Scan(&audits)
	if audits != 5 {
		t.Errorf("audit rows = %d, want 5 (one per successful save)", audits)
	}
	if rec = f.doFrom(t, myIP, f.mentor, http.MethodPut, path, `{}`); rec.Code != http.StatusForbidden {
		t.Errorf("non-security member: got %d, want 403", rec.Code)
	}
}

// TestSwitchOrg_AppliesTargetPolicy: a user in several orgs cannot switch into
// one whose policy refuses them, and stays in the org they were in.
func TestSwitchOrg_AppliesTargetPolicy(t *testing.T) {
	f := newCRFixture(t)
	f.h.policy = orgpolicy.NewStore(f.pool, testredis.New(t))
	ctx := context.Background()

	var strict string
	if err := f.pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, status) VALUES ('Strict', 'strict-org', 'active') RETURNING id`).Scan(&strict); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, 'learner', 'active')`, strict, f.owner); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx,
		`INSERT INTO org_auth_config (org_id, ip_allowlist, require_mfa, mfa_grace_days, mfa_required_since)
		 VALUES ($1, '{10.0.0.0/8}', true, 0, now() - interval '1 day')`, strict); err != nil {
		t.Fatal(err)
	}
	body := `{"org_id":"` + strict + `"}`

	rec := f.doFrom(t, "198.51.100.9", f.owner, http.MethodPost, "/api/orgs/switch", body)
	if rec.Code != http.StatusForbidden || errCode(rec) != orgpolicy.CodeIPBlocked {
		t.Fatalf("blocked IP: got %d %s, want 403 %s", rec.Code, rec.Body, orgpolicy.CodeIPBlocked)
	}
	rec = f.doFrom(t, "10.2.3.4", f.owner, http.MethodPost, "/api/orgs/switch", body)
	if rec.Code != http.StatusForbidden || errCode(rec) != orgpolicy.CodeMFARequired {
		t.Fatalf("no MFA: got %d %s, want 403 %s", rec.Code, rec.Body, orgpolicy.CodeMFARequired)
	}
	var active *string
	_ = f.pool.QueryRow(ctx, `SELECT active_org_id::text FROM users WHERE id = $1`, f.owner).Scan(&active)
	if active != nil {
		t.Errorf("a refused switch moved the user to %s", *active)
	}

	if _, err := f.pool.Exec(ctx, `INSERT INTO user_mfa (user_id, secret_enc, enabled_at) VALUES ($1, '\x00', now())`, f.owner); err != nil {
		t.Fatal(err)
	}
	f.h.policy.Invalidate(ctx, strict)
	if rec = f.doFrom(t, "10.2.3.4", f.owner, http.MethodPost, "/api/orgs/switch", body); rec.Code != http.StatusOK {
		t.Errorf("allowed IP with MFA: got %d %s, want 200", rec.Code, rec.Body)
	}
}
