package workspace

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// CreateAssignmentWorkspace handles POST /api/group-projects/{projectID}/workspaces.
func (h *Handler) CreateAssignmentWorkspace(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CreateAssignmentWorkspaceRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	p, err := h.service.CreateAssignmentWorkspace(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "projectID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, p)
}
