package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/accessrequests"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/emaillog"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/orgs"
	"github.com/mindforge/backend/internal/platformaudit/auditapi"
	"github.com/mindforge/backend/internal/platformoverview"
	"github.com/mindforge/backend/internal/platformorgs"
	"github.com/mindforge/backend/internal/platformpayments"
	"github.com/mindforge/backend/internal/platformstaff"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/mindforge/backend/internal/sitestatus"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/whatsnew"
)

// TestPlatformTierGuards pins who may reach platform routes: staff routes
// admit platform_admin and the platform owner, owner-only routes admit just the
// owner, and a platform_admin who belongs to no org is denied every org-scoped
// route (platform staff get no tenant content access). A guard denial is any
// 403; anything else means the guard let the request through.
func TestPlatformTierGuards(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	var orgID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (name, slug, status) VALUES ('Tier Org', 'tier-org', 'active') RETURNING id`,
	).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	personas := []string{"user", "platform_admin", "super_admin"}
	userIDs := map[string]string{}
	for _, role := range personas {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, $2, $3) RETURNING id`,
			fmt.Sprintf("tier-%s@%s", role, testdomain.Domain), role, role).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", role, err)
		}
		userIDs[role] = id
	}

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb))
	cfg := &config.Config{}
	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	orgs.NewHandler(cfg, pool, nil, nil, nil, nil).RegisterRoutes(r, perms)
	accessrequests.New(pool, cfg).RegisterPlatformRoutes(r)
	sitestatus.New(pool).RegisterPlatformRoutes(r)
	pricing.New(pool).RegisterPlatformRoutes(r)
	whatsnew.New(pool).RegisterPlatformRoutes(r)
	ent := entitlements.New(pool, orgID)
	features.New(pool, ent.Service, rdb).RegisterPlatformRoutes(r)
	ent.RegisterPlatformRoutes(r)
	jobs.NewHTTPHandler(pool, rdb, cfg, nil).RegisterRoutes(r, perms)
	opsalert.NewHTTPHandler(pool, opsalert.NewService(pool, nil)).RegisterRoutes(r)
	platformstaff.New(pool).RegisterPlatformRoutes(r)
	platformorgs.NewRouter(pool, platformorgs.New(pool)).RegisterPlatformRoutes(r)
	platformpayments.NewRouter(pool, platformpayments.New(pool, nil, nil, nil, nil)).RegisterPlatformRoutes(r)
	emaillog.NewRouter(pool, emaillog.New(pool)).RegisterPlatformRoutes(r)
	auditapi.New(pool).RegisterPlatformRoutes(r)
	platformoverview.New(pool).RegisterPlatformRoutes(r)
	labsHandler := labs.NewHandler(labs.NewRepo(pool), nil, pool, rdb, "", "", nil)
	labsHandler.RegisterAdminRoutes(r, perms)
	labsHandler.RegisterPlatformRoutes(r, 0, 0)

	staffRoutes := []string{
		"/api/admin/orgs",
		"/api/admin/change-requests",
		"/api/admin/access-requests",
		"/api/admin/pricing",
		"/api/admin/whats-new",
		"/api/admin/feature-groups",
		"/api/admin/orgs/" + orgID + "/feature-flags",
		"/api/admin/platform/lab-economics",
		"/api/admin/platform/overview",
		"/api/admin/platform/email/log",
		"/api/admin/platform/email/suppressions",
		"/api/admin/labs/warm-pools",
	}
	ownerRoutes := []string{
		"/api/admin/plan-limits/individual_free",
		"/api/admin/jobs",
		"/api/admin/ops-alert-rules",
		"/api/admin/signup-mode",
		"/api/admin/site-status",
		"/api/admin/platform/staff",
		"/api/admin/platform/orgs",
		"/api/admin/platform/orgs/" + orgID,
		"/api/admin/platform/payments/purchases",
		"/api/admin/platform/payments/events",
		"/api/admin/platform/payments/revenue",
		"/api/admin/audit-log",
		"/api/admin/platform/staff/lookup?email=nobody%40example.com",
		"/api/admin/access-requests/" + orgID + "/approve",
	}
	// Org-scoped routes behind a membership or permission check: no tier opens them.
	tenantRoutes := []string{
		"/api/orgs/" + orgID + "/members",
		"/api/orgs/" + orgID + "/auth-config",
		"/api/admin/labs/usage",
	}

	check := func(path, persona string, want bool) {
		t.Helper()
		method := http.MethodGet
		// Approving invites into the default org: owner only, unlike the staff-readable list.
		if strings.HasSuffix(path, "/approve") {
			method = http.MethodPost
		}
		req := httptest.NewRequest(method, path, nil)
		req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userIDs[persona], OrgID: orgID}))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if got := rec.Code != http.StatusForbidden; got != want {
			t.Errorf("%s %s as %s: allowed=%v (status %d: %s), want %v",
				method, path, persona, got, rec.Code, strings.TrimSpace(rec.Body.String()), want)
		}
	}
	for _, p := range personas {
		for _, path := range staffRoutes {
			check(path, p, p != "user")
		}
		for _, path := range ownerRoutes {
			check(path, p, p == "super_admin")
		}
		for _, path := range tenantRoutes {
			if p == "platform_admin" || p == "user" {
				check(path, p, false)
			}
		}
	}
}
