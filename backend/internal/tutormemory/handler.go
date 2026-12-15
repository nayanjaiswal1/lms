package tutormemory

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
)

func (s *Service) RegisterRoutes(r chi.Router) {
	r.Get("/api/tutor/memory", s.handleGet)
	r.Delete("/api/tutor/memory", s.handleClear)
	r.Put("/api/tutor/memory", s.handleSetEnabled)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	m, err := s.Get(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load tutor memory.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, m)
}

func (s *Service) handleClear(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := s.Clear(r.Context(), claims.OrgID, claims.UserID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to clear tutor memory.")
		return
	}
	s.respond(w, r, claims)
}

func (s *Service) handleSetEnabled(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Enabled == nil {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "enabled is required.")
		return
	}
	if err := s.SetEnabled(r.Context(), claims.OrgID, claims.UserID, *req.Enabled); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to update tutor memory.")
		return
	}
	s.respond(w, r, claims)
}

func (s *Service) respond(w http.ResponseWriter, r *http.Request, claims *auth.Claims) {
	m, err := s.Get(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load tutor memory.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, m)
}
