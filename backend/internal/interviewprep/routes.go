package interviewprep

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/practice"
)

func New(pool *pgxpool.Pool, cfg *config.Config, aiProvider ai.LLMProvider, practiceSvc *practice.Service, know *knowledge.Service) *Handler {
	repo := NewRepo(pool)
	executor := assessment.NewExecutor(cfg)
	practiceRepo := practice.NewRepo(pool)
	service := NewService(repo, aiProvider, executor, practiceSvc, practiceRepo, cfg, pool, know)
	return &Handler{Service: service, repo: repo}
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r = r.With(authz.RequirePermission(authzSvc, practice.PermUse))
	r.With(middleware.Idempotency(h.repo.pool)).Post("/api/interview-prep", h.CreatePlan)
	r.Get("/api/interview-prep", h.ListPlans)
	r.Get("/api/interview-prep/{planID}", h.GetPlan)
	r.Get("/api/interview-prep/{planID}/report", h.GetReport)
	r.Post("/api/interview-prep/{planID}/rounds/{roundID}/items/{itemID}/submit", h.SubmitCodingItem)
}
