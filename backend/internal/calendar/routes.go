package calendar

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
)

type Router struct {
	handler *Handler
	Service *Service
}

func New(pool *pgxpool.Pool, authzSvc *authz.Service, cfg *config.Config) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, authzSvc, cfg)
	return &Router{handler: &Handler{service: service, cfg: cfg}, Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/calendar/events", rt.handler.ListEvents)
	r.Post("/api/calendar/events", rt.handler.CreateEvent)
	r.Get("/api/calendar/events/{eventID}", rt.handler.GetEvent)
	r.Patch("/api/calendar/events/{eventID}", rt.handler.UpdateEvent)
	r.Delete("/api/calendar/events/{eventID}", rt.handler.DeleteEvent)
	r.Patch("/api/calendar/events/{eventID}/notes", rt.handler.UpdateNotes)
	r.Patch("/api/calendar/events/{eventID}/complete", rt.handler.SetCompleted)
	r.Post("/api/calendar/events/{eventID}/rsvp", rt.handler.RSVP)
	r.Post("/api/calendar/events/{eventID}/invite", rt.handler.InviteExternal)
	r.Post("/api/calendar/invites/{token}/accept", rt.handler.AcceptInvite)
	r.Post("/api/calendar/events.ics/token", rt.handler.MintFeedToken)
}

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/calendar/events.ics", rt.handler.EventsICS)
}
