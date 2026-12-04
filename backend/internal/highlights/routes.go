package highlights

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/jobs"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/practice"
)

type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
}

func New(pool *pgxpool.Pool, provider ai.LLMProvider, jobsRegistry *jobs.Registry) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, provider, jobsRegistry)
	return &Router{handler: newHandler(service), pool: pool}
}

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, practice.PermUse))
		r.Post("/api/highlights", rt.handler.Create)
		r.With(apimiddleware.Idempotency(rt.pool)).Post("/api/highlights/explain", rt.handler.Explain)
		r.Get("/api/highlights", rt.handler.List)
		r.Patch("/api/highlights/{highlightID}/revision", rt.handler.ToggleRevision)
	})

	r.Group(func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))
		r.Get("/api/admin/highlights/analytics", rt.handler.Analytics)
	})
}
