package coupons

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
)

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool) *Router {
	repo := NewRepo(pool)
	service := NewService(repo)
	return &Router{handler: &Handler{service: service}, Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	manageCoupons := authz.RequirePermission(authzSvc, PermissionManageCoupons)

	r.Group(func(r chi.Router) {
		r.Use(manageCoupons)
		r.Post("/api/coupons", rt.handler.Create)
		r.Get("/api/coupons", rt.handler.List)
		r.Get("/api/coupons/{couponID}", rt.handler.Get)
		r.Patch("/api/coupons/{couponID}", rt.handler.Update)
		r.Delete("/api/coupons/{couponID}", rt.handler.Deactivate)
	})
}
