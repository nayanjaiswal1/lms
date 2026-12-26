package ppp

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
)

type view struct {
	Settings  Settings  `json:"settings"`
	Countries []Country `json:"countries"`
}

func (s *Service) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermManage)).Group(func(r chi.Router) {
		r.Get("/api/org/regional-pricing", s.handleGet)
		r.Put("/api/org/regional-pricing", s.handlePut)
	})
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	st, err := s.Settings(r.Context(), claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load regional pricing.")
		return
	}
	s.writeView(w, r, st)
}

func (s *Service) handlePut(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Settings
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	st, err := s.SaveSettings(r.Context(), claims.OrgID, claims.UserID, req)
	if errors.Is(err, ErrInvalid) {
		httputil.WriteError(w, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to save regional pricing.")
		return
	}
	s.writeView(w, r, defaults(st))
}

func (s *Service) writeView(w http.ResponseWriter, r *http.Request, st Settings) {
	countries, err := s.Countries(r.Context(), st)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load regional pricing.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, view{Settings: st, Countries: countries})
}
