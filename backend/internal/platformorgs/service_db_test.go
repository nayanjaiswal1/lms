package platformorgs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz/sysrole"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/pagination"
)

type fixture struct {
	pool        *pgxpool.Pool
	svc         *Service
	invalidated *[]string
}

func (f fixture) user(t *testing.T, name, role string) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name, platform_role, email_verified) VALUES ($1, $2, $3, true) RETURNING id`,
		fmt.Sprintf("%s@%s", name, testdomain.Domain), name, role).Scan(&id); err != nil {
		t.Fatalf("seed user %s: %v", name, err)
	}
	return id
}

func (f fixture) org(t *testing.T, slug string) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(),
		`INSERT INTO organizations (slug, name) VALUES ($1, $1) RETURNING id`, slug).Scan(&id); err != nil {
		t.Fatalf("seed org %s: %v", slug, err)
	}
	return id
}

func (f fixture) member(t *testing.T, orgID, userID, role string) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(),
		`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, $3)`, orgID, userID, role); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	if err := sysrole.Sync(context.Background(), f.pool, orgID, userID, role, ""); err != nil {
		t.Fatalf("seed member roles: %v", err)
	}
}

func (f fixture) status(t *testing.T, orgID string) (status string, deleteAfter *time.Time) {
	t.Helper()
	if err := f.pool.QueryRow(context.Background(),
		`SELECT status, delete_after FROM organizations WHERE id = $1`, orgID).Scan(&status, &deleteAfter); err != nil {
		t.Fatal(err)
	}
	return status, deleteAfter
}

func newFixture(t *testing.T) fixture {
	pool := testdb.New(t)
	invalidated := &[]string{}
	record := func(_ context.Context, userID, orgID string) error {
		*invalidated = append(*invalidated, orgID+":"+userID)
		return nil
	}
	return fixture{pool: pool, svc: New(pool, nil, record), invalidated: invalidated}
}

func (f fixture) sessionVersion(t *testing.T, userID string) int {
	t.Helper()
	var v int
	if err := f.pool.QueryRow(context.Background(), `SELECT session_version FROM users WHERE id = $1`, userID).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := f.user(t, "po-staff", "super_admin")
	learner := f.user(t, "po-learner", "user")
	org := f.org(t, "po-life")
	f.member(t, org, learner, "owner")

	if err := f.svc.Suspend(ctx, owner, "00000000-0000-0000-0000-00000000dead", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown org: err=%v, want ErrNotFound", err)
	}

	if _, err := f.pool.Exec(ctx, `UPDATE organizations SET status = 'onboarding' WHERE id = $1`, org); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := f.svc.Suspend(ctx, owner, org, "abuse"); err != nil {
			t.Fatalf("suspend: %v", err)
		}
	}
	if s, _ := f.status(t, org); s != "suspended" {
		t.Fatalf("status = %s, want suspended", s)
	}
	if err := f.svc.Restore(ctx, owner, org); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if s, _ := f.status(t, org); s != "onboarding" {
		t.Fatalf("restored status = %s, want onboarding", s)
	}
	if err := f.svc.Restore(ctx, owner, org); err != nil {
		t.Fatalf("restore noop: %v", err)
	}

	f.svc.now = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	if err := f.svc.Suspend(ctx, owner, org, ""); err != nil {
		t.Fatal(err)
	}
	until, err := f.svc.ScheduleDeletion(ctx, owner, org, "churned")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(DeletionGrace); !until.Equal(want) {
		t.Errorf("delete_after = %v, want %v", until, want)
	}
	f.svc.now = func() time.Time { return time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC) }
	if again, err := f.svc.ScheduleDeletion(ctx, owner, org, ""); err != nil || !again.Equal(until) {
		t.Errorf("repeat delete: %v err=%v, want the original deadline %v", again, err, until)
	}
	if err := f.svc.Suspend(ctx, owner, org, ""); !errors.Is(err, ErrAlreadyArchived) {
		t.Errorf("suspend archived: err=%v, want ErrAlreadyArchived", err)
	}
	if s, da := f.status(t, org); s != "archived" || da == nil {
		t.Errorf("status=%s delete_after=%v, want archived with a deadline", s, da)
	}
	var members int
	_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM org_members WHERE org_id = $1 AND status = 'active'`, org).Scan(&members)
	if members != 1 {
		t.Errorf("members after delete = %d, want 1 (no data loss)", members)
	}
	if err := f.svc.Restore(ctx, owner, org); err != nil {
		t.Fatalf("restore deleted: %v", err)
	}
	if s, da := f.status(t, org); s != "onboarding" || da != nil {
		t.Errorf("after restore status=%s delete_after=%v, want onboarding and none", s, da)
	}

	want := []string{
		"org.suspended org:" + org, "org.restored org:" + org,
		"org.suspended org:" + org, "org.deletion_scheduled org:" + org, "org.restored org:" + org,
	}
	got := auditassert.Rows(t, f.pool, owner)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("audit rows = %v, want %v", got, want)
	}
}

func TestTransferOwnership(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	staff := f.user(t, "po-t-staff", "super_admin")
	oldOwner, coOwner, admin, learner, outsider :=
		f.user(t, "po-t-old", "user"), f.user(t, "po-t-co", "user"), f.user(t, "po-t-admin", "user"),
		f.user(t, "po-t-learner", "user"), f.user(t, "po-t-out", "user")
	org := f.org(t, "po-transfer")
	f.member(t, org, oldOwner, "owner")
	f.member(t, org, coOwner, "owner")
	f.member(t, org, admin, "admin")
	f.member(t, org, learner, "learner")
	other := f.org(t, "po-transfer-other")
	f.member(t, other, outsider, "owner")

	if err := f.svc.TransferOwnership(ctx, staff, org, outsider); !errors.Is(err, ErrNotMember) {
		t.Errorf("non-member: err=%v, want ErrNotMember", err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE org_members SET status = 'suspended' WHERE org_id = $1 AND user_id = $2`, org, learner); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.TransferOwnership(ctx, staff, org, learner); !errors.Is(err, ErrNotMember) {
		t.Errorf("suspended member: err=%v, want ErrNotMember", err)
	}
	versionsBefore := map[string]int{}
	for _, u := range []string{oldOwner, coOwner, admin, learner} {
		versionsBefore[u] = f.sessionVersion(t, u)
	}
	if err := f.svc.TransferOwnership(ctx, staff, org, admin); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	for _, u := range []string{oldOwner, coOwner, admin} {
		if got := f.sessionVersion(t, u); got != versionsBefore[u]+1 {
			t.Errorf("session_version for %s = %d, want %d", u, got, versionsBefore[u]+1)
		}
	}
	if got := f.sessionVersion(t, learner); got != versionsBefore[learner] {
		t.Errorf("learner session_version changed to %d", got)
	}
	wantInvalidated := map[string]bool{org + ":" + admin: true, org + ":" + oldOwner: true, org + ":" + coOwner: true}
	if len(*f.invalidated) != len(wantInvalidated) {
		t.Errorf("invalidated = %v, want the new owner and both old owners", *f.invalidated)
	}
	for _, k := range *f.invalidated {
		if !wantInvalidated[k] {
			t.Errorf("unexpected invalidation %s", k)
		}
	}
	roles := map[string]string{}
	rows, err := f.pool.Query(ctx, `SELECT user_id::text, role FROM org_members WHERE org_id = $1`, org)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var u, r string
		_ = rows.Scan(&u, &r)
		roles[u] = r
	}
	rows.Close()
	if roles[admin] != "owner" || roles[oldOwner] != "admin" || roles[coOwner] != "admin" {
		t.Errorf("roles = %v, want the admin promoted and both old owners demoted", roles)
	}
	holdsOwnerRole := func(userID string) bool {
		var held bool
		_ = f.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id
			  WHERE ur.user_id = $1 AND ur.org_id = $2 AND r.name = 'org_owner')`, userID, org).Scan(&held)
		return held
	}
	if !holdsOwnerRole(admin) || holdsOwnerRole(oldOwner) || holdsOwnerRole(coOwner) {
		t.Errorf("org_owner role: new=%v old=%v co=%v, want only the new owner", holdsOwnerRole(admin), holdsOwnerRole(oldOwner), holdsOwnerRole(coOwner))
	}
	if err := f.svc.TransferOwnership(ctx, staff, org, admin); !errors.Is(err, ErrAlreadyOwner) {
		t.Errorf("repeat: err=%v, want ErrAlreadyOwner", err)
	}
	var orgAudit int
	_ = f.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action = 'org.ownership_transferred'`, org).Scan(&orgAudit)
	if orgAudit != 1 {
		t.Errorf("org audit rows = %d, want 1", orgAudit)
	}
	if got := auditassert.Rows(t, f.pool, staff); fmt.Sprint(got) != fmt.Sprint([]string{"org.ownership_transferred org:" + org}) {
		t.Errorf("platform audit = %v", got)
	}

	if err := f.svc.Suspend(ctx, staff, org, ""); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.TransferOwnership(ctx, staff, org, oldOwner); !errors.Is(err, ErrOrgHeld) {
		t.Errorf("suspended org: err=%v, want ErrOrgHeld", err)
	}
}

func TestSuspendedOrgIsolation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	staff := f.user(t, "po-i-staff", "super_admin")
	both := f.user(t, "po-i-both", "user")
	orgA, orgB := f.org(t, "po-iso-a"), f.org(t, "po-iso-b")
	f.member(t, orgA, both, "owner")
	f.member(t, orgB, both, "learner")

	r := chi.NewRouter()
	r.Route("/orgs/{id}", func(r chi.Router) {
		r.Use(apimiddleware.RequireOrgMember(f.pool))
		r.Get("/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	})
	r.With(apimiddleware.RequireActiveOrg(f.pool)).Get("/jwt", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	code := func(path, jwtOrg string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: both, OrgID: jwtOrg}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	check := func(label string, a, b int) {
		t.Helper()
		if got := code("/orgs/"+orgA, orgA); got != a {
			t.Errorf("%s: member route org A = %d, want %d", label, got, a)
		}
		if got := code("/jwt", orgA); got != a {
			t.Errorf("%s: jwt gate org A = %d, want %d", label, got, a)
		}
		if got := code("/orgs/"+orgB, orgB); got != b {
			t.Errorf("%s: member route org B = %d, want %d", label, got, b)
		}
		if got := code("/jwt", orgB); got != b {
			t.Errorf("%s: jwt gate org B = %d, want %d", label, got, b)
		}
	}
	check("active", 200, 200)
	if err := f.svc.Suspend(ctx, staff, orgA, ""); err != nil {
		t.Fatal(err)
	}
	check("suspended", 403, 200)
	if err := f.svc.Restore(ctx, staff, orgA); err != nil {
		t.Fatal(err)
	}
	check("restored", 200, 200)
	if _, err := f.svc.ScheduleDeletion(ctx, staff, orgA, ""); err != nil {
		t.Fatal(err)
	}
	check("deleted", 403, 200)
}

func TestListAndGet(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	staff := f.user(t, "po-l-staff", "super_admin")
	owner := f.user(t, "po-l-owner", "user")
	a, b := f.org(t, "po-list-alpha"), f.org(t, "po-list-beta")
	f.member(t, a, owner, "owner")
	if err := f.svc.Suspend(ctx, staff, b, ""); err != nil {
		t.Fatal(err)
	}

	page, err := f.svc.List(ctx, pagination.Params{Limit: 10}, ListFilter{Search: "po-list"})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("search: %d items err=%v, want 2", len(page.Items), err)
	}
	page, _ = f.svc.List(ctx, pagination.Params{Limit: 10}, ListFilter{Search: "po-list", Status: "suspended"})
	if len(page.Items) != 1 || page.Items[0].ID != b {
		t.Errorf("status filter = %+v, want only org b", page.Items)
	}
	page, _ = f.svc.List(ctx, pagination.Params{Limit: 1}, ListFilter{Search: "po-list"})
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Errorf("page of 1: items=%d next=%q, want a next cursor", len(page.Items), page.NextCursor)
	}

	d, err := f.svc.Get(ctx, a)
	if err != nil || len(d.Owners) != 1 || d.Owners[0].UserID != owner || len(d.Members) != 1 {
		t.Fatalf("detail = %+v err=%v", d, err)
	}
	if _, err := f.svc.Get(ctx, "00000000-0000-0000-0000-00000000dead"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown org: err=%v", err)
	}
}
