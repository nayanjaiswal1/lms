package project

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
	r.Post("/api/projects", rt.handler.CreateProject)
	r.Get("/api/projects", rt.handler.GetProjects)
}
