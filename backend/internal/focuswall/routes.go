package focuswall

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Router struct {
	handler *Handler
}

func New(pool *pgxpool.Pool) *Router {
	repo := NewRepo(pool)
	service := NewService(repo)
	return &Router{handler: newHandler(service)}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/focus-wall/notes", rt.handler.Create)
	r.Get("/api/focus-wall/notes", rt.handler.ListMine)
	r.Patch("/api/focus-wall/notes/{noteID}", rt.handler.Update)
	r.Delete("/api/focus-wall/notes/{noteID}", rt.handler.Delete)

	r.Get("/api/focus-wall/categories", rt.handler.ListCategories)
	r.Post("/api/focus-wall/categories", rt.handler.CreateCategory)
	r.Delete("/api/focus-wall/categories/{categoryID}", rt.handler.DeleteCategory)
}
