package orgs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type crFixture struct {
	pool                      *pgxpool.Pool
	h                         *Handler
	router                    chi.Router
	orgID                     string
	owner, mentor, staff, bob string
}

func newCRFixture(t *testing.T) *crFixture {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	f := &crFixture{pool: pool}
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (name, slug, status) VALUES ('CR Org', 'cr-org', 'active') RETURNING id`,
	).Scan(&f.orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	seed := func(name, platformRole, label string, roles ...string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, email_verified, platform_role) VALUES ($1, $2, true, $3) RETURNING id`,
			fmt.Sprintf("%s@%s", name, testdomain.Domain), name, platformRole,
		).Scan(&id); err != nil {
			t.Fatalf("seed user %s: %v", name, err)
		}
		if label == "" {
			return id
		}
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, $3, 'active')`, f.orgID, id, label); err != nil {
			t.Fatalf("seed member %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO user_roles (user_id, role_id, org_id) SELECT $1, id, $2 FROM roles WHERE is_system AND name = ANY($3)`,
			id, f.orgID, roles); err != nil {
			t.Fatalf("seed roles %s: %v", name, err)
		}
		return id
	}
	f.owner = seed("cr-owner", "user", "owner", "tenant_admin", "org_owner")
	f.mentor = seed("cr-mentor", "user", "mentor", "mentor")
	f.staff = seed("cr-staff", "platform_admin", "")
	f.bob = seed("cr-staff2", "platform_admin", "")

	// Unreachable Redis: the permission cache misses and every check reads the database.
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb))
	f.h = NewHandler(&config.Config{}, pool, nil, nil, nil, nil)
	f.router = chi.NewRouter()
	f.h.RegisterRoutes(f.router, perms)
	return f
}

func (f *crFixture) do(t *testing.T, userID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID, OrgID: f.orgID}))
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func (f *crFixture) request(t *testing.T, kind string, payload any) *ChangeRequest {
	t.Helper()
	cr, err := f.h.createChangeRequest(context.Background(), f.orgID, f.owner, kind, payload)
	if err != nil {
		t.Fatalf("create %s request: %v", kind, err)
	}
	return cr
}

func (f *crFixture) ssoEnabled() bool {
	var on bool
	err := f.pool.QueryRow(context.Background(), `SELECT sso_enabled FROM org_auth_config WHERE org_id = $1`, f.orgID).Scan(&on)
	return err == nil && on // no row yet means never applied
}

func TestChangeRequest_StateMachine(t *testing.T) {
	f := newCRFixture(t)
	ctx := context.Background()
	on := true

	// Duplicate pending request of the same kind and target is refused.
	cr := f.request(t, kindAuthConfig, authConfigPayload{SSOEnabled: &on})
	if _, err := f.h.createChangeRequest(ctx, f.orgID, f.owner, kindAuthConfig, authConfigPayload{SSOEnabled: &on}); !errors.Is(err, ErrDuplicatePending) {
		t.Fatalf("duplicate pending: err=%v, want ErrDuplicatePending", err)
	}
	if f.ssoEnabled() {
		t.Fatal("change applied before approval")
	}

	// The requester cannot approve their own request.
	if _, err := f.h.decideChangeRequest(ctx, cr.ID, f.owner, true, ""); !errors.Is(err, ErrSelfDecision) {
		t.Fatalf("self approval: err=%v, want ErrSelfDecision", err)
	}

	// Approve applies once and records the decider; a second approval is refused
	// and must not re-apply (flip the setting back first to prove it).
	got, err := f.h.decideChangeRequest(ctx, cr.ID, f.staff, true, "ok")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if got.Status != crApproved || got.DecidedBy == nil || got.DecidedBy.ID != f.staff || !f.ssoEnabled() {
		t.Fatalf("after approve: status=%s decided_by=%v sso=%v", got.Status, got.DecidedBy, f.ssoEnabled())
	}
	if _, err := f.pool.Exec(ctx, `UPDATE org_auth_config SET sso_enabled = false WHERE org_id = $1`, f.orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.h.decideChangeRequest(ctx, cr.ID, f.bob, true, ""); !errors.Is(err, ErrChangeNotPending) {
		t.Fatalf("double approve: err=%v, want ErrChangeNotPending", err)
	}
	if f.ssoEnabled() {
		t.Fatal("second approval re-applied the change")
	}

	// Reject leaves the org untouched.
	rej := f.request(t, kindAIConnector, aiConnectorPayload{Enabled: false})
	if got, err = f.h.decideChangeRequest(ctx, rej.ID, f.staff, false, "not now"); err != nil || got.Status != crRejected || got.DecisionNote == nil || *got.DecisionNote != "not now" {
		t.Fatalf("reject: %+v err=%v", got, err)
	}
	// Both decisions are in the platform audit log (the refused ones are not).
	wantAudit := []string{"org_change_request.approved org_change_request:" + cr.ID, "org_change_request.rejected org_change_request:" + rej.ID}
	if got := auditassert.Rows(t, f.pool, f.staff); !slices.Equal(got, wantAudit) {
		t.Fatalf("platform audit = %v, want %v", got, wantAudit)
	}
	var settings int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM org_settings WHERE org_id = $1 AND ai_connector IS NOT NULL`, f.orgID).Scan(&settings); err != nil || settings != 0 {
		t.Fatalf("rejected request touched org settings: rows=%d err=%v", settings, err)
	}

	// Cancel frees the slot for a new identical request; cancelling twice is refused.
	c := f.request(t, kindAIConnector, aiConnectorPayload{Enabled: true})
	if got, err = f.h.cancelChangeRequest(ctx, f.orgID, c.ID, f.owner); err != nil || got.Status != crCancelled {
		t.Fatalf("cancel: %+v err=%v", got, err)
	}
	if _, err := f.h.cancelChangeRequest(ctx, f.orgID, c.ID, f.owner); !errors.Is(err, ErrChangeNotPending) {
		t.Fatalf("second cancel: err=%v, want ErrChangeNotPending", err)
	}
	f.request(t, kindAIConnector, aiConnectorPayload{Enabled: true})

	// An approval whose precondition fails rolls back and stays pending.
	const ghost = "00000000-0000-0000-0000-00000000dead"
	bad := f.request(t, kindDomainRemove, domainRemovePayload{Target: ghost})
	if _, err := f.h.decideChangeRequest(ctx, bad.ID, f.staff, true, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("approve with missing domain: err=%v, want ErrNotFound", err)
	}
	if again, err := getChangeRequest(ctx, f.pool, bad.ID); err != nil || again.Status != crPending {
		t.Fatalf("failed approval left %+v err=%v, want pending", again, err)
	}

	page, err := listChangeRequests(ctx, f.pool, changeRequestFilter{OrgID: f.orgID, Status: crPending}, pagination.Params{Limit: 10})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("pending list: %d items err=%v, want 2", len(page.Items), err)
	}
}

func TestGatedRoute_OwnerQueuesStaffApplies(t *testing.T) {
	f := newCRFixture(t)
	path := "/api/orgs/" + f.orgID + "/ai-connector-config"

	rec := f.do(t, f.owner, http.MethodPatch, path, `{"enabled":false}`)
	var body struct {
		Data struct {
			Pending       bool           `json:"pending"`
			ChangeRequest *ChangeRequest `json:"change_request"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if rec.Code != http.StatusAccepted || !body.Data.Pending || body.Data.ChangeRequest == nil || body.Data.ChangeRequest.Status != crPending {
		t.Fatalf("owner PATCH: %d %s, want 202 pending", rec.Code, rec.Body.String())
	}
	if rec := f.do(t, f.owner, http.MethodPatch, path, `{"enabled":false}`); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate PATCH: %d, want 409", rec.Code)
	}

	// The platform owner who also owns the org applies immediately.
	if _, err := f.pool.Exec(context.Background(), `UPDATE users SET platform_role = 'super_admin' WHERE id = $1`, f.owner); err != nil {
		t.Fatal(err)
	}
	if rec := f.do(t, f.owner, http.MethodPatch, path, `{"enabled":true}`); rec.Code != http.StatusOK {
		t.Fatalf("staff PATCH: %d %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestListMembers_ViewMembersGetsDirectoryOnly(t *testing.T) {
	f := newCRFixture(t)
	path := "/api/orgs/" + f.orgID + "/members"

	mentor := f.do(t, f.mentor, http.MethodGet, path, "").Body.String()
	if strings.Contains(mentor, "@") || strings.Contains(mentor, `"email"`) || strings.Contains(mentor, "joined_at") {
		t.Fatalf("view_members response leaks member details: %s", mentor)
	}
	if owner := f.do(t, f.owner, http.MethodGet, path, "").Body.String(); !strings.Contains(owner, `"email"`) {
		t.Fatalf("manage_members response lost email: %s", owner)
	}
}
