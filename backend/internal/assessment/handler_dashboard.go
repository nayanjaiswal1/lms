package assessment

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) GetGroupAnalytics(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	analytics, err := h.repo.GroupAnalytics(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, analytics)
}
