package assessment

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) AssessmentAnalytics(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	stats, err := h.repo.AssessmentAnalytics(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

func (h *Handler) ListAssessmentAttempts(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.ListAssessmentAttempts(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"), "", p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) ListMyAssessmentAttempts(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.ListAssessmentAttempts(r.Context(), claims.OrgID, httputil.URLParam(r, "assessmentID"), claims.UserID, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) AttemptProctoringLog(w http.ResponseWriter, r *http.Request) {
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
	if att.OrgID != claims.OrgID {
		writeDomainError(w, ErrNotFound)
		return
	}
	events, err := h.repo.ListEvents(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	review, err := h.repo.AttemptReview(r.Context(), attemptID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	assessmentTitle, err := h.repo.GetAssessmentTitle(r.Context(), att.AssessmentID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"attempt": att, "events": events, "review": review, "assessment_title": assessmentTitle,
	})
}

func (h *Handler) MyAnalytics(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	stats, err := h.repo.StudentAnalytics(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

func (h *Handler) ListMyResults(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.ListResultsForUser(r.Context(), claims.OrgID, claims.UserID, p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) OrgAnalytics(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ids, _, err := h.groupsSvc.MentoredIDs(r.Context(), claims)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
		return
	}
	stats, err := h.repo.OrgAnalytics(r.Context(), claims.OrgID, ids)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}
