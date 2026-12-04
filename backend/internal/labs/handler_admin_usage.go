package labs

import (
	"net/http"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxUsageWindowDays       = 365
	defaultUsageWindowDays   = 30
	defaultUsageStudentLimit = 50
	maxUsageStudentLimit     = 200
)

type labUsageResponse struct {
	WindowDays int                  `json:"window_days"`
	Org        *OrgLabUsage         `json:"org"`
	ByCourse   []CourseLabUsageRow  `json:"by_course"`
	ByStudent  []StudentLabUsageRow `json:"by_student"`
}

func (h *Handler) HandleGetLabUsage(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	days := defaultUsageWindowDays
	if raw := r.URL.Query().Get("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxUsageWindowDays {
			httputil.WriteError(w, http.StatusBadRequest, "days must be between 1 and 365.")
			return
		}
		days = parsed
	}
	studentLimit := defaultUsageStudentLimit
	if raw := r.URL.Query().Get("student_limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxUsageStudentLimit {
			httputil.WriteError(w, http.StatusBadRequest, "student_limit must be between 1 and 200.")
			return
		}
		studentLimit = parsed
	}
	window := time.Duration(days) * 24 * time.Hour

	org, err := h.repo.GetOrgLabUsage(r.Context(), claims.OrgID, window)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	byCourse, err := h.repo.GetCourseLabUsage(r.Context(), claims.OrgID, window)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	byStudent, err := h.repo.GetStudentLabUsage(r.Context(), claims.OrgID, window, studentLimit)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, labUsageResponse{
		WindowDays: days,
		Org:        org,
		ByCourse:   byCourse,
		ByStudent:  byStudent,
	})
}
