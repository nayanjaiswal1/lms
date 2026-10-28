package messaging

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/groups"
)

type Router struct {
	handler *Handler
}

func New(pool *pgxpool.Pool, perms *authz.Service, groupsSvc *groups.Service) *Router {
	repo := NewRepo(pool)
	service := NewService(repo)
	return &Router{handler: &Handler{service: service, repo: repo, perms: perms, groups: groupsSvc}}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	perms := rt.handler.perms

	// Group messages — members, mentors and moderators can list and post (checked in the handler)
	r.Get("/api/groups/{groupID}/messages", rt.handler.ListMessages)
	r.Post("/api/groups/{groupID}/messages", rt.handler.PostMessage)
	r.Patch("/api/messages/{msgID}", rt.handler.EditMessage)
	r.Delete("/api/messages/{msgID}", rt.handler.DeleteMessage)
	r.Post("/api/messages/{msgID}/reactions", rt.handler.React)

	// Moderation — messaging.moderate
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, PermModerate))
		r.Post("/api/messages/{msgID}/resolve", rt.handler.ResolveMessage)
		r.Post("/api/messages/{msgID}/pin", rt.handler.PinMessage)
		r.Post("/api/messages/{msgID}/promote-faq", rt.handler.PromoteToFAQ)
		r.Put("/api/courses/{courseID}/faqs/order", rt.handler.ReorderFAQs)
	})

	// FAQs — any authenticated user can list
	r.Get("/api/courses/{courseID}/faqs", rt.handler.ListFAQs)
	r.Get("/api/courses/{courseID}/faqs/similar", rt.handler.GetSimilarFAQs)

	// FAQ management — course authors (courses.edit)
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, "courses.edit"))
		r.Post("/api/courses/{courseID}/faqs", rt.handler.CreateFAQ)
		r.Patch("/api/faqs/{faqID}", rt.handler.UpdateFAQ)
		r.Delete("/api/faqs/{faqID}", rt.handler.DeleteFAQ)
	})
}
