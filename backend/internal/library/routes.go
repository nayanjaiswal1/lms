package library

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
)

func New(pool *pgxpool.Pool, coursesRepo *courses.Repo, labsRepo *labs.Repo, labsSvc *labs.Service, assessmentRepo *assessment.Repo) *Handler {
	repo := NewRepo(pool)
	service := NewService(pool, repo, coursesRepo, labsRepo, labsSvc, assessmentRepo)
	return NewHandler(service)
}

func (h *Handler) Service() *Service { return h.service }

func (h *Handler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, "courses.edit"))
		r.Get("/api/library", h.HandleList)
		r.Get("/api/library/{kind}/{id}/preview", h.HandlePreview)
		r.Post("/api/library/{kind}/{id}/try", h.HandleTry)
		r.Post("/api/sections/{sectionID}/library-items", h.HandleAttach)
	})
}
