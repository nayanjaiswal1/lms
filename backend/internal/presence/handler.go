package presence

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/middleware"
)

const (
	maxKindLen = 32
	maxRefLen  = 200
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.With(optionalAuth).Post("/api/public/presence", h.Ping)
	r.With(optionalAuth).Post("/api/public/presence/online", h.Online)
	r.Get("/api/public/presence/{kind}/{ref}", h.Stats)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, ErrBadID):
		httputil.WriteError(w, http.StatusBadRequest, "Invalid anonymous id.")
	case errors.Is(err, ErrBadBucket):
		httputil.WriteError(w, http.StatusUnprocessableEntity, "bucket must be 0 to 5 and percent 0 to 100.")
	case errors.Is(err, ErrIssueLimited):
		w.Header().Set("Retry-After", "3600")
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
	default:
		slog.Error("presence: request failed", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
	}
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	var req PingRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Kind == "" || len(req.Kind) > maxKindLen || req.Ref == "" || len(req.Ref) > maxRefLen || len(req.ID) > 128 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "kind and ref are required.")
		return
	}
	var userID string
	if c, ok := auth.GetClaims(r.Context()); ok {
		userID = c.UserID
	}
	res, err := h.svc.Ping(r.Context(), req, userID, middleware.ClientIP(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) Online(w http.ResponseWriter, r *http.Request) {
	var req PingRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Kind == "" || len(req.Kind) > maxKindLen || req.Ref == "" || len(req.Ref) > maxRefLen || len(req.ID) > 128 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "kind and ref are required.")
		return
	}
	var userID string
	if c, ok := auth.GetClaims(r.Context()); ok {
		userID = c.UserID
	}
	res, err := h.svc.Online(r.Context(), req, userID, middleware.ClientIP(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	ref, err := url.PathUnescape(chi.URLParam(r, "ref"))
	if err != nil || len(ref) > maxRefLen {
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
		return
	}
	st, err := h.svc.Stats(r.Context(), chi.URLParam(r, "kind"), ref)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300, s-maxage=600")
	httputil.WriteJSON(w, http.StatusOK, st)
}
