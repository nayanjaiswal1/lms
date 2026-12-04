package moderation

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
)

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool, authzSvc *authz.Service) *Router {
	repo := NewRepo(pool)
	service := NewService(repo)
	return &Router{handler: &Handler{service: service, authzSvc: authzSvc}, Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/content-reports", rt.handler.CreateReport)

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(rt.handler.authzSvc, PermissionModerate))
		r.Get("/api/content-reports", rt.handler.ListReports)
		r.Get("/api/content-reports/counts", rt.handler.ReportCounts)
		r.Patch("/api/content-reports/{reportID}", rt.handler.Resolve)
	})
}
