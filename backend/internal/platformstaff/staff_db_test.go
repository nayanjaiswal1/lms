package platformstaff

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSetRole_Rules(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	rt := New(pool)

	seed := func(name, role, status string, verified bool) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, platform_role, status, email_verified) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			fmt.Sprintf("%s@%s", name, testdomain.Domain), name, role, status, verified,
		).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	owner := seed("ps-owner", "super_admin", "active", true)
	otherOwner := seed("ps-owner2", "super_admin", "active", true)
	learner := seed("ps-learner", "user", "active", true)
	unverified := seed("ps-unverified", "user", "active", false)
	suspended := seed("ps-suspended", "user", "suspended", true)

	for name, tc := range map[string]struct {
		target string
		role   string
		want   error
	}{
		"cannot change self":          {owner, "user", ErrSelf},
		"target must be active":       {suspended, "platform_admin", ErrNotActive},
		"promotion needs verified":    {unverified, "platform_admin", ErrEmailUnverified},
		"target must exist":           {"00000000-0000-0000-0000-00000000dead", "platform_admin", ErrNotFound},
	} {
		if _, err := rt.SetRole(ctx, owner, tc.target, tc.role); !errors.Is(err, tc.want) {
			t.Errorf("%s: err=%v, want %v", name, err, tc.want)
		}
	}

	version := func() int {
		var v int
		if err := pool.QueryRow(ctx, `SELECT session_version FROM users WHERE id = $1`, learner).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	before := version()
	if m, err := rt.SetRole(ctx, owner, learner, "platform_admin"); err != nil || m.PlatformRole != "platform_admin" {
		t.Fatalf("promote: %+v err=%v", m, err)
	}
	if m, err := rt.SetRole(ctx, owner, learner, "user"); err != nil || m.PlatformRole != "user" {
		t.Fatalf("demote: %+v err=%v", m, err)
	}
	if got := version(); got != before+2 {
		t.Errorf("session_version = %d, want %d (bumped on promote and demote)", got, before+2)
	}
	if m, err := rt.SetRole(ctx, owner, otherOwner, "user"); err != nil || m.PlatformRole != "user" {
		t.Fatalf("demote other owner: %+v err=%v", m, err)
	}
	var ownerAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform_audit_logs WHERE target_user_id = $1 AND action = $2`, otherOwner, actionOwnerOff).Scan(&ownerAudits); err != nil || ownerAudits != 1 {
		t.Errorf("owner demotion audit rows = %d err=%v, want 1", ownerAudits, err)
	}

	var audits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform_audit_logs WHERE target_user_id = $1`, learner).Scan(&audits); err != nil || audits != 2 {
		t.Errorf("audit rows = %d err=%v, want 2", audits, err)
	}
}

func TestLookup_ExactEmailOnly(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	email := "ps-lookup@" + testdomain.Domain
	if _, err := pool.Exec(ctx, `INSERT INTO users (email, name, email_verified) VALUES ($1, 'Lookup Person', true)`, email); err != nil {
		t.Fatal(err)
	}
	rt := New(pool)
	for name, tc := range map[string]struct {
		email string
		want  int
	}{
		"case-insensitive hit": {"PS-Lookup@" + testdomain.Domain, http.StatusOK},
		"no such account":      {"nobody@" + testdomain.Domain, http.StatusNotFound},
		"partial is not a hit": {"ps-lookup", http.StatusUnprocessableEntity},
	} {
		rec := httptest.NewRecorder()
		rt.lookup(rec, httptest.NewRequest(http.MethodGet, "/lookup?email="+url.QueryEscape(tc.email), nil))
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", name, rec.Code, tc.want)
		}
	}
}
