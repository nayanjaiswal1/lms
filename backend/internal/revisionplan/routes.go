package revisionplan

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
)

func New(pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Handler {
	repo := NewRepo(pool)
	service := NewService(repo, pool, jobsRegistry)
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/api/courses/{courseID}/revision-plan", h.Generate)
	r.Get("/api/courses/{courseID}/revision-plan/me", h.GetMine)
	r.Get("/api/courses/{courseID}/revision-skill", h.GetSkill)
}
