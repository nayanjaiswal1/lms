package practice

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/knowledge"
)

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool, provider ai.LLMProvider, know *knowledge.Service) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, provider, know)
	return &Router{handler: &Handler{service: service, repo: repo}, Service: service}
}

const PermUse = "practice.use"

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/practice/technologies", rt.handler.ListTechnologies)
		r.Get("/api/practice/sessions/{sessionID}", rt.handler.GetSession)
		r.Patch("/api/practice/sessions/{sessionID}", rt.handler.UpdateSessionStatus)
		r.Post("/api/practice/sessions/{sessionID}/items/{position}/answer", rt.handler.SubmitAnswer)
	})
}
