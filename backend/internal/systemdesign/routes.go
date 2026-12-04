package systemdesign

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
)

const PermUse = "content.system_design"

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool, coursesRepo *courses.Repo, provider ai.LLMProvider) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, coursesRepo, provider)
	return &Router{handler: newHandler(service), Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/modules/{moduleID}/design/attempts", rt.handler.ListAttempts)
		r.Post("/api/modules/{moduleID}/design/attempts", rt.handler.CreateAttempt)
		r.Get("/api/modules/{moduleID}/design/attempts/{attemptID}", rt.handler.GetAttempt)
		r.Put("/api/modules/{moduleID}/design/attempts/{attemptID}/scene", rt.handler.SaveScene)
		r.Post("/api/modules/{moduleID}/design/attempts/{attemptID}/feedback", rt.handler.GenerateFeedback)

		r.Get("/api/modules/{moduleID}/design/chat", rt.handler.ListChat)
		r.Post("/api/modules/{moduleID}/design/chat", rt.handler.SendChatMessage)
	})
}
