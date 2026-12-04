package workspace

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) PlanningBoard(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	board, err := h.service.BuildPlanningBoard(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, board)
}

func (h *Handler) PlanningIssues(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	issues, err := h.service.BuildPlanningIssues(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, issues)
}
