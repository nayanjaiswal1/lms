package codesim

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
)

const PermReview = "integrity.review"

var writeError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrFlagNotFound: {Status: http.StatusNotFound, Message: "Flag not found."},
	ErrBadStatus:    {Status: http.StatusBadRequest, Message: "Status must be open, dismissed or confirmed.", Code: "bad_status"},
}, "Something went wrong.")

func (s *Service) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, PermReview)).Group(func(r chi.Router) {
		r.Get("/api/similarity-flags", s.handleList)
		r.Get("/api/similarity-flags/{flagID}", s.handleGet)
		r.Put("/api/similarity-flags/{flagID}", s.handleReview)
	})
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	status := r.URL.Query().Get("status")
	if status == "" {
		status = StatusOpen
	}
	page, err := s.List(r.Context(), claims.OrgID, status, p)
	if err != nil {
		writeError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	d, err := s.Get(r.Context(), claims.OrgID, httputil.URLParam(r, "flagID"))
	if err != nil {
		writeError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

func (s *Service) handleReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := s.Review(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "flagID"), req.Status); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
