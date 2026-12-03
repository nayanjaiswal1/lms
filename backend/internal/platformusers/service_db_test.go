package platformusers

import (
	"net/http"
	"net/http/httptest"

	"context"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/auth"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSupportActions(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := New(pool, nil, time.Hour)

	seed := func(name, role string, verified bool) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role, email_verified) VALUES ($1, $2, $3, $4) RETURNING id`,
			fmt.Sprintf("%s@%s", name, testdomain.Domain), name, role, verified).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	owner := seed("pu-owner", "super_admin", true)
	otherOwner := seed("pu-owner2", "super_admin", true)
	learner := seed("pu-learner", "user", false)
	version := func() (v int) {
		if err := pool.QueryRow(ctx, `SELECT session_version FROM users WHERE id = $1`, learner).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Self and other owners are off limits for every action.
	for name, err := range map[string]error{
		"self suspend":  svc.SetStatus(ctx, owner, owner, "suspended", ""),
		"owner suspend": svc.SetStatus(ctx, owner, otherOwner, "suspended", ""),
		"owner mfa":     svc.ResetMFA(ctx, owner, otherOwner),
		"owner revoke":  svc.RevokeSessions(ctx, owner, otherOwner),
	} {
		if !errors.Is(err, ErrSelf) && !errors.Is(err, ErrOwner) {
			t.Errorf("%s: err=%v, want ErrSelf/ErrOwner", name, err)
		}
	}
	if err := svc.SetStatus(ctx, owner, "00000000-0000-0000-0000-00000000dead", "suspended", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: err=%v, want ErrNotFound", err)
	}
	if err := svc.SetStatus(ctx, owner, learner, "deactivated", ""); !errors.Is(err, ErrBadStatus) {
		t.Errorf("bad status: err=%v", err)
	}

	// Suspend ends sessions (version bump + refresh tokens), restore is audited; a repeat is a no-op.
	if _, err := pool.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id) VALUES ($1, 'pu-hash', now() + interval '1 day', gen_random_uuid())`, learner); err != nil {
		t.Fatal(err)
	}
	v0 := version()
	for i := 0; i < 2; i++ {
		if err := svc.SetStatus(ctx, owner, learner, "suspended", "abuse"); err != nil {
			t.Fatalf("suspend: %v", err)
		}
	}
	var revoked bool
	if err := pool.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM refresh_tokens WHERE token_hash = 'pu-hash'`).Scan(&revoked); err != nil || !revoked {
		t.Errorf("refresh token revoked=%v err=%v", revoked, err)
	}
	if got := version(); got != v0+1 {
		t.Errorf("session_version = %d, want %d (one bump for the real change)", got, v0+1)
	}
	if err := svc.SetStatus(ctx, owner, learner, "active", ""); err != nil {
		t.Fatalf("restore: %v", err)
	}

	// MFA reset needs MFA, removes recovery codes with it, and leaves passkeys.
	if err := svc.ResetMFA(ctx, owner, learner); !errors.Is(err, ErrNoMFA) {
		t.Errorf("reset without mfa: err=%v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_mfa (user_id, secret_enc, enabled_at) VALUES ($1, '\x00', now())`, learner); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_mfa_recovery_codes (user_id, code_hash) VALUES ($1, 'rc1')`, learner); err != nil {
		t.Fatal(err)
	}
	var passkey string
	if err := pool.QueryRow(ctx,
		`INSERT INTO webauthn_credentials (user_id, credential_id, public_key) VALUES ($1, '\x01', '\x02') RETURNING id`, learner).Scan(&passkey); err != nil {
		t.Fatal(err)
	}
	d, err := svc.Get(ctx, learner)
	if err != nil || !d.MFA.Enabled || d.MFA.RecoveryRemaining != 1 || len(d.Passkeys) != 1 {
		t.Fatalf("detail before reset: %+v err=%v", d, err)
	}
	if err := svc.ResetMFA(ctx, owner, learner); err != nil {
		t.Fatalf("reset mfa: %v", err)
	}
	if d, _ = svc.Get(ctx, learner); d.MFA.Enabled || d.MFA.RecoveryRemaining != 0 || len(d.Passkeys) != 1 {
		t.Errorf("after reset: mfa=%+v passkeys=%d, want mfa off and passkey kept", d.MFA, len(d.Passkeys))
	}
	if err := svc.RemovePasskey(ctx, owner, learner, passkey); err != nil {
		t.Fatalf("remove passkey: %v", err)
	}
	if err := svc.RemovePasskey(ctx, owner, learner, passkey); !errors.Is(err, ErrNoPasskey) {
		t.Errorf("remove twice: err=%v", err)
	}

	// Verification is queued once as a job + token, only for unverified accounts.
	if err := svc.ResendVerification(ctx, owner, learner); err != nil {
		t.Fatalf("resend: %v", err)
	}
	var tokens, jobs int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM auth_tokens WHERE user_id = $1 AND purpose = 'email_verify'`, learner).Scan(&tokens)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE handler = 'email.send' AND payload->>'to' = $1`, fmt.Sprintf("pu-learner@%s", testdomain.Domain)).Scan(&jobs)
	if tokens != 1 || jobs != 1 {
		t.Errorf("tokens=%d jobs=%d, want 1 and 1", tokens, jobs)
	}
	if err := svc.ResendVerification(ctx, owner, otherOwner); !errors.Is(err, ErrOwner) {
		t.Errorf("resend to owner: err=%v", err)
	}

	v1 := version()
	if err := svc.RevokeSessions(ctx, owner, learner); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if got := version(); got != v1+1 {
		t.Errorf("revoke: session_version = %d, want %d", got, v1+1)
	}

	want := []string{
		"user.suspended user:" + learner, "user.restored user:" + learner,
		"user.mfa_reset user:" + learner, "user.passkey_removed user:" + learner,
		"user.verification_resent user:" + learner, "user.sessions_revoked user:" + learner,
	}
	got := auditassert.Rows(t, pool, owner)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("audit rows = %v, want %v", got, want)
	}
}

func TestListErased(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var id string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name, status, status_reason, status_changed_at) VALUES ($1, 'Deleted User', 'deactivated', $2, now()) RETURNING id`,
		"pu-erased@"+testdomain.Domain, privacy.DeletionReason).Scan(&id); err != nil {
		t.Fatal(err)
	}
	page, err := New(pool, nil, time.Hour).ListErased(ctx, pagination.Params{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range page.Items {
		found = found || a.ID == id
	}
	if !found {
		t.Errorf("erased account %s missing from %+v", id, page.Items)
	}
}

// Staff who are not the owner must not reach any of the support endpoints.
func TestRoutesAreOwnerOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var staff, target string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, 'pu-staff', 'platform_admin') RETURNING id`,
		"pu-staff@"+testdomain.Domain).Scan(&staff); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'pu-target') RETURNING id`,
		"pu-target@"+testdomain.Domain).Scan(&target); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	NewRouter(pool, New(pool, nil, time.Hour)).RegisterPlatformRoutes(r)

	for method, path := range map[string]string{
		http.MethodGet:    "/api/admin/platform/users/" + target + "/",
		http.MethodPost:   "/api/admin/platform/users/" + target + "/mfa/reset",
		http.MethodDelete: "/api/admin/platform/users/" + target + "/passkeys/" + target,
	} {
		req := httptest.NewRequest(method, path, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: staff}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as platform_admin: status %d, want 403", method, path, rec.Code)
		}
	}
}
