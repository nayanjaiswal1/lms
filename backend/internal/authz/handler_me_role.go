package authz

import (
	"errors"
	"net/http"

	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) HandleGetMyRoles(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	roles, err := h.svc.MyRoles(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load roles.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"roles": roles})
}

func (h *Handler) HandleSetActiveRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req struct {
		RoleID *string `json:"role_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.RoleID != nil && !isValidUUID(*req.RoleID) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid role.")
		return
	}
	err := h.svc.SetActiveRole(r.Context(), claims.UserID, claims.OrgID, req.RoleID)
	if errors.Is(err, ErrRoleNotHeld) {
		httputil.WriteError(w, http.StatusNotFound, "You do not hold this role.")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to switch role.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
