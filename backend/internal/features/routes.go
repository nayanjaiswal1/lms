package features

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	ent "github.com/mindforge/backend/internal/entitlements"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/redis/go-redis/v9"
)

// Router wires the features domain into the main chi router.
type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
	service *Service
}

// New builds the features Router with its full dependency graph.
// entitlementsSvc resolves which pricing tier gates the keys in
// entitlements.OrgGateKeys/IndividualGateKeys — see Service.Resolve.
func New(pool *pgxpool.Pool, entitlementsSvc *ent.Service, rdb *redis.Client) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, entitlementsSvc, rdb)
	return &Router{handler: newHandler(service), pool: pool, service: service}
}

// Service exposes the resolver so non-HTTP surfaces (the MCP server) honour the same flags.
func (rt *Router) Service() *Service { return rt.service }

// RequireFeature returns middleware that 403s callers not entitled to key.
func (rt *Router) RequireFeature(key string) func(http.Handler) http.Handler {
	return rt.service.RequireFeature(key)
}

// RegisterRoutes mounts feature endpoints under the caller's authenticated group.
// The caller must have already applied requireAuth + requireCSRF middleware.
func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/features", rt.handler.GetMyFeatures)
	r.Get("/api/me/recap-prompt", rt.handler.GetRecapPrompt)
	r.Put("/api/me/recap", rt.handler.SetRecap)
}

// RegisterOrgAdminRoutes mounts the org admin's per-member feature-flags
// surface: a holder of admin.manage_org in the {id} org grants or revokes a feature for one
// member, scoped to features the org itself already has enabled. Distinct
// path segment ("user-features") from internal/orgs's own "/members/..."
// routes so this package needs no dependency on internal/orgs.
func (rt *Router) RegisterOrgAdminRoutes(r chi.Router, perms *authz.Service) {
	r.Route("/api/orgs/{id}/user-features/{memberID}", func(r chi.Router) {
		r.Use(apimiddleware.RequireOrgMember(rt.pool))
		r.Use(authz.RequireOrgCtxPermission(perms, "admin.manage_org"))

		r.Get("/", rt.handler.ListMemberFeatureFlags)
		r.Patch("/{key}", rt.handler.SetMemberFeatureFlag)
		r.Delete("/{key}", rt.handler.ClearMemberFeatureFlag)
	})
}

// RegisterPlatformRoutes mounts the platform admin's (super_admin) per-org
// feature-flags surface and the feature groups (preview cohorts).
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/feature-groups", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))

		r.Get("/", rt.handler.ListGroups)
		r.Post("/", rt.handler.CreateGroup)
		r.Put("/{slug}/features/{key}", rt.handler.AddGroupFeature)
		r.Delete("/{slug}/features/{key}", rt.handler.RemoveGroupFeature)
		r.Get("/{slug}/members", rt.handler.ListGroupMembers)
		r.Post("/{slug}/members", rt.handler.AddGroupMember)
		r.Delete("/{slug}/members/{userID}", rt.handler.RemoveGroupMember)
	})
	r.Route("/api/admin/orgs/{id}/feature-flags", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))

		r.Get("/", rt.handler.AdminListOrgFeatureFlags)
		r.Patch("/{key}", rt.handler.AdminSetOrgFeatureFlag)
		r.Delete("/{key}", rt.handler.AdminClearOrgFeatureFlag)
	})
}
