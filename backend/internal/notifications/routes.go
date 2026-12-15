package notifications

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
)

type Router struct {
	handler *Handler
	Service *Service
}

func NewRouter(pool *pgxpool.Pool, jobsRegistry *jobs.Registry, delivery Delivery) *Router {
	service := NewService(pool, jobsRegistry, delivery)
	return &Router{handler: NewHandler(service), Service: service}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Get("/api/notifications", rt.handler.List)
	r.Get("/api/notifications/unread-count", rt.handler.UnreadCount)
	r.Post("/api/notifications/{id}/read", rt.handler.MarkRead)
	r.Post("/api/notifications/read-all", rt.handler.MarkAllRead)
	r.Delete("/api/notifications", rt.handler.ClearAll)
	r.Delete("/api/notifications/{id}", rt.handler.Delete)
	r.Get("/api/push/config", rt.handler.PushConfig)
	r.Post("/api/me/push-subscriptions", rt.handler.SavePushSubscription)
	r.Delete("/api/me/push-subscriptions", rt.handler.DeletePushSubscription)
}
