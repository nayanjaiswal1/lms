package privacy

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/storage"
)

// Router wires the privacy (data export/deletion) HTTP API.
type Router struct {
	handler *Handler
}

// New wires the privacy package's repo/service/handler dependency graph.
// cache is flushed after account deletion so the dead session is rejected at
// once; stepUp re-verifies the caller before export and deletion.
func New(pool *pgxpool.Pool, cache *session.Cache, store storage.StorageClient, stepUp auth.StepUp) *Router {
	repo := NewRepo(pool, store)
	service := NewService(repo, cache)
	return &Router{handler: &Handler{service: service, pool: pool, stepUp: stepUp}}
}

// RegisterRoutes mounts the privacy API onto the given router.
// Caller has already applied RequireAuth + RequireCSRF middleware.
func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/privacy/export", rt.handler.HandleExport)
	r.Post("/api/privacy/delete-account", rt.handler.HandleDeleteAccount)
	r.Get("/api/privacy/settings", rt.handler.HandleGetSettings)
	r.Put("/api/privacy/ai-consent", rt.handler.HandleSetAIConsent)
	r.Put("/api/privacy/nominee", rt.handler.HandleSetNominee)
}
