package privacy

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/tenant"
	"github.com/nayanjaiswal1/kit/storage"
)

type Router struct {
	handler *Handler
}

func New(pool *pgxpool.Pool, cache *session.Cache, store storage.StorageClient, stepUp auth.StepUp) *Router {
	repo := NewRepo(pool, store)
	service := NewService(repo, cache)
	return &Router{handler: &Handler{service: service, pool: pool, stepUp: stepUp}}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.With(tenant.AllOrgsHandler).Post("/api/privacy/export", rt.handler.HandleExport)
	r.With(tenant.AllOrgsHandler).Post("/api/privacy/delete-account", rt.handler.HandleDeleteAccount)
	r.Get("/api/privacy/settings", rt.handler.HandleGetSettings)
	r.Put("/api/privacy/ai-consent", rt.handler.HandleSetAIConsent)
	r.Put("/api/privacy/nominee", rt.handler.HandleSetNominee)
}
