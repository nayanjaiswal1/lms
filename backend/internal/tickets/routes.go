package tickets

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
)

type Router struct {
	handler *Handler
	Service *Service

	Repo *Repo
}

func New(pool *pgxpool.Pool, authzSvc *authz.Service, cfg *config.Config) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, cfg)
	return &Router{
		handler: &Handler{service: service, authzSvc: authzSvc},
		Service: service,
		Repo:    repo,
	}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/tickets", rt.handler.CreateSupportTicket)
	r.Get("/api/tickets/me", rt.handler.ListMine)

	r.Get("/api/tickets", rt.handler.ListQueue)

	r.Get("/api/tickets/{ticketID}", rt.handler.Get)
	r.Get("/api/tickets/{ticketID}/messages", rt.handler.ListMessages)
	r.Post("/api/tickets/{ticketID}/messages", rt.handler.SendMessage)

	r.Delete("/api/tickets/{ticketID}", rt.handler.Delete)
	r.Patch("/api/tickets/{ticketID}/status", rt.handler.SetStatus)
	r.Patch("/api/tickets/{ticketID}/properties", rt.handler.SetProperties)
}
