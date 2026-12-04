package entitlements

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
)

type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
	Service *Service
}

func New(pool *pgxpool.Pool, defaultOrgID string) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, defaultOrgID)
	return &Router{handler: newHandler(service), pool: pool, Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/usage", rt.handler.GetMyUsage)
}

func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/plan-limits/{tierID}", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))

		r.Get("/", rt.handler.AdminListPlanLimits)
		r.Put("/{key}", rt.handler.AdminSetPlanLimit)
	})
	r.Group(func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))

		r.Get("/api/admin/users", rt.handler.AdminSearchUsers)
		r.Post("/api/admin/users/tiers/bulk", rt.handler.AdminBulkSetUsersTier)
		r.Put("/api/admin/users/{id}/tier", rt.handler.AdminSetUserTier)
		r.Get("/api/admin/users/{id}/tier-history", rt.handler.AdminUserTierHistory)
		r.Put("/api/admin/users/{id}/session-limit", rt.handler.AdminSetUserSessionLimit)
		r.Put("/api/admin/orgs/{id}/tier", rt.handler.AdminSetOrgTier)
	})
}
