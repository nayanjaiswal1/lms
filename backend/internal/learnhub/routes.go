package learnhub

import "github.com/go-chi/chi/v5"

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/learn/hub-stats", h.GetStats)
}
