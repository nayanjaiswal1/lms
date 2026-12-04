package pricing

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
)

type Router struct {
	handler *Handler
	pool    *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Router {
	repo := NewRepo(pool)
	service := NewService(repo)
	return &Router{handler: newHandler(service), pool: pool}
}

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/pricing", rt.handler.ListPublic)
}

func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/pricing", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))

		r.Get("/", rt.handler.AdminList)
		r.Patch("/{id}", rt.handler.AdminUpdate)
	})
}
