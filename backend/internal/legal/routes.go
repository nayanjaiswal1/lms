package legal

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/legal/status", rt.handler.HandleStatus)
	r.Post("/api/legal/accept", rt.handler.HandleAccept)
}
