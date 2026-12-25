package experiments

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrUnknown: {Status: http.StatusNotFound, Message: "Experiment not found."},
}, "Something went wrong.")

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/experiments/{key}", h.variant)
}

func (h *Handler) RegisterPlatformRoutes(r chi.Router, superAdmin func(http.Handler) http.Handler) {
	r.Route("/api/admin/platform/experiments", func(r chi.Router) {
		r.Use(superAdmin)
		r.Get("/", h.list)
		r.Put("/{key}/running", h.setRunning)
	})
}

func (h *Handler) variant(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Variant(r.Context(), claims.UserID, chi.URLParam(r, "key"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"variant": v})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) setRunning(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var in struct {
		Running bool `json:"running"`
	}
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	if err := h.svc.SetRunning(r.Context(), claims.UserID, chi.URLParam(r, "key"), in.Running); err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
