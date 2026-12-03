package orgdata

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
)

// Permission is held by org owners only (see migration 011).
const Permission = "admin.manage_security"

// Handler serves the org data routes.
type Handler struct{ svc *Service }

// NewHandler builds the handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// RegisterRoutes mounts the routes under /api/org/data, owner-only.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Route("/api/org/data", func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, Permission))
		r.Get("/exports", h.list)
		r.Post("/exports", h.request)
		r.Get("/exports/{id}/download", h.download)
		r.Get("/retention", h.getRetention)
		r.Put("/retention", h.putRetention)
	})
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, what string, err error) {
	slog.ErrorContext(r.Context(), "orgdata: "+what, "error", err)
	httputil.WriteError(w, http.StatusInternalServerError, "Could not "+what+".")
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := h.svc.List(r.Context(), claims.OrgID)
	if err != nil {
		h.fail(w, r, "load exports", err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) request(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	e, err := h.svc.Request(r.Context(), claims.OrgID, claims.UserID)
	switch {
	case errors.Is(err, ErrExportInProgress):
		httputil.WriteErrorCode(w, http.StatusConflict, "export_in_progress", "An export is already being prepared.")
	case err != nil:
		h.fail(w, r, "start the export", err)
	default:
		httputil.WriteJSON(w, http.StatusAccepted, e)
	}
}

func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	if _, err := uuid.Parse(id); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid export id.")
		return
	}
	data, err := h.svc.Download(r.Context(), claims.OrgID, claims.UserID, id)
	if errors.Is(err, ErrExportNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "This export is not available. It may have expired.")
		return
	}
	if err != nil {
		h.fail(w, r, "download the export", err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="org-export-`+id[:8]+`.zip"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func (h *Handler) getRetention(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ret, err := h.svc.Retention(r.Context(), claims.OrgID)
	if err != nil {
		h.fail(w, r, "load the retention setting", err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ret)
}

func (h *Handler) putRetention(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req Retention
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		httputil.WriteErrorCode(w, http.StatusUnprocessableEntity, "invalid_retention", err.Error())
		return
	}
	if err := h.svc.SetRetention(r.Context(), claims.OrgID, claims.UserID, req); err != nil {
		h.fail(w, r, "save the retention setting", err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, req)
}
