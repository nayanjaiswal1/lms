package mistakes

import (
	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/practice"
)

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r = r.With(authz.RequirePermission(authzSvc, practice.PermUse))
	r.Get("/api/mistakes", h.HandleList)
	r.Post("/api/mistakes", h.HandleCreate)
	r.Get("/api/mistakes/summary", h.HandleSummary)
	r.Get("/api/mistakes/weak-spots", h.HandleWeakSpots)
}
