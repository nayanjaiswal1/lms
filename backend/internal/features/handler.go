package features

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/auth"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service *Service
}

func newHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetMyFeatures(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	cfg, err := h.service.Resolve(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		slog.Error("features: resolve", "user_id", claims.UserID, "org_id", claims.OrgID, "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not resolve features.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, cfg)
}

type setFeatureFlagRequest struct {
	Enabled bool `json:"enabled"`
}

func (h *Handler) AdminListOrgFeatureFlags(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")
	flags, err := h.service.ListOrgFeatureFlags(r.Context(), orgID)
	if err != nil {
		writeFeatureFlagError(w, err, "Could not list feature flags.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"flags": flags})
}

func (h *Handler) AdminSetOrgFeatureFlag(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	orgID := chi.URLParam(r, "id")
	key := chi.URLParam(r, "key")

	var req setFeatureFlagRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.service.SetOrgFeatureFlag(r.Context(), orgID, key, req.Enabled, claims.UserID); err != nil {
		writeFeatureFlagError(w, err, "Could not update feature flag.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) AdminClearOrgFeatureFlag(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	orgID := chi.URLParam(r, "id")
	key := chi.URLParam(r, "key")

	if err := h.service.ClearOrgFeatureFlag(r.Context(), orgID, key, claims.UserID); err != nil {
		writeFeatureFlagError(w, err, "Could not clear feature flag.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListMemberFeatureFlags(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "memberID")

	flags, err := h.service.ListUserFeatureFlags(r.Context(), orgCtx.OrgID, userID)
	if err != nil {
		writeFeatureFlagError(w, err, "Could not list feature flags.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"flags": flags})
}

func (h *Handler) SetMemberFeatureFlag(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "memberID")
	key := chi.URLParam(r, "key")

	var req setFeatureFlagRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.service.SetUserFeatureFlag(r.Context(), orgCtx.OrgID, userID, key, req.Enabled, claims.UserID); err != nil {
		writeFeatureFlagError(w, err, "Could not update feature flag.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) ClearMemberFeatureFlag(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}

	userID := chi.URLParam(r, "memberID")
	key := chi.URLParam(r, "key")

	if err := h.service.ClearUserFeatureFlag(r.Context(), orgCtx.OrgID, userID, key); err != nil {
		writeFeatureFlagError(w, err, "Could not clear feature flag.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeFeatureFlagError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, ErrUnknownFeatureKey):
		httputil.WriteError(w, http.StatusNotFound, "Unknown feature key.")
	case errors.Is(err, ErrFeatureNotOrgEnabled):
		httputil.WriteError(w, http.StatusConflict, "The organisation has not enabled this feature.")
	case errors.Is(err, ErrOrgNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Organisation not found.")
	case errors.Is(err, ErrNotOrgMember):
		httputil.WriteError(w, http.StatusNotFound, "Member not found.")
	default:
		httputil.WriteError(w, http.StatusInternalServerError, fallback)
	}
}
