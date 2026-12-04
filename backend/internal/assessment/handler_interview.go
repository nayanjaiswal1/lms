package assessment

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) HandleGetEvaluationStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	attemptID := httputil.URLParam(r, "attemptID")
	att, err := h.repo.GetAttempt(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if att.UserID != claims.UserID {
		writeDomainError(w, ErrNotAttemptOwner)
		return
	}
	status, err := h.repo.GetEvaluationStatus(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, status)
}

func (h *Handler) HandleGetEvaluation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	attemptID := httputil.URLParam(r, "attemptID")
	att, err := h.repo.GetAttempt(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if att.UserID != claims.UserID {
		writeDomainError(w, ErrNotAttemptOwner)
		return
	}
	eval, err := h.repo.GetEvaluation(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, eval)
}

func (h *Handler) HandleCompareEvaluations(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	attemptID := httputil.URLParam(r, "attemptID")
	otherID := httputil.URLParam(r, "otherID")

	att, err := h.repo.GetAttempt(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if att.UserID != claims.UserID {
		writeDomainError(w, ErrNotAttemptOwner)
		return
	}
	other, err := h.repo.GetAttempt(r.Context(), otherID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if other.UserID != claims.UserID {
		writeDomainError(w, ErrNotAttemptOwner)
		return
	}

	evalA, err := h.repo.GetEvaluation(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	evalB, err := h.repo.GetEvaluation(r.Context(), otherID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"attempt_a": evalA,
		"attempt_b": evalB,
	})
}

func (h *Handler) HandleStudentProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	progress, err := h.repo.GetStudentProgress(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, progress)
}

func (h *Handler) HandleSkillTrends(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	trends, err := h.repo.GetSkillTrends(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"skill_trends": trends})
}

func (h *Handler) HandleReviewQueue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	limit := httputil.QueryInt(r, "limit", 50)
	offset := httputil.QueryInt(r, "offset", 0)
	if limit > 200 {
		limit = 200
	}
	groupIDs, _, err := h.groupsSvc.MentoredIDs(r.Context(), claims)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
		return
	}
	items, err := h.repo.GetReviewQueue(r.Context(), claims.OrgID, groupIDs, limit, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}
