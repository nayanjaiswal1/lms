package authz

import (
	"net/http"
	"slices"

	"github.com/mindforge/backend/internal/httputil"
)

// HandleGetMyPermissions returns the full set of permission codes for the
// authenticated user within their current tenant.
//
// GET /api/me/permissions
func (h *Handler) HandleGetMyPermissions(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getClaims(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	codes, err := h.svc.GetEffectivePermissions(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load permissions.")
		return
	}

	// Wiki and Workspaces are invite-only: an active or invited project member
	// sees both even though their role does not carry the codes.
	if !slices.Contains(codes, permWiki) || !slices.Contains(codes, permProjectsView) {
		member, err := h.svc.repo.IsProjectMember(r.Context(), claims.UserID, claims.OrgID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to load permissions.")
			return
		}
		if member {
			codes = withCodes(codes, permWiki, permProjectsView)
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"permissions": codes})
}

const (
	permWiki         = "content.wiki"
	permProjectsView = "projects.view"
)

// withCodes returns codes plus any of extra it lacks, without mutating the
// (possibly cached) input slice.
func withCodes(codes []string, extra ...string) []string {
	out := slices.Clone(codes)
	for _, c := range extra {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
