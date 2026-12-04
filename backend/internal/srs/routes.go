package srs

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
)

const PermUse = "content.srs"

func New(pool *pgxpool.Pool) *Handler {
	return NewHandler(pool)
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermUse)).Group(func(r chi.Router) {
		r.Get("/api/srs/due", h.GetDueCards)
		r.Get("/api/srs/struggling", h.GetStrugglingCards)
		r.Post("/api/srs/review", h.ReviewCard)
		r.Post("/api/srs/cards", h.CreateCard)
	})
}
