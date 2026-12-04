package feedback

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Router struct {
	handler *Handler
}

func New(pool *pgxpool.Pool, mentorship MentorshipVerifier) *Router {
	repo := NewRepo(pool)
	service := NewService(repo, mentorship)
	return &Router{handler: &Handler{service: service}}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Post("/api/feedback", rt.handler.SubmitFeedback)
	r.Get("/api/feedback/{subjectType}/{subjectID}/me", rt.handler.GetMyFeedback)
	r.Get("/api/feedback/{subjectType}/{subjectID}", rt.handler.ListFeedback)
}
