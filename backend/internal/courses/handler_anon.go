package courses

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxAnonMigrateItems = 500

func (h *Handler) MigrateAnonProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	course, err := h.repo.GetCourse(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if !course.IsPublic {
		writeDomainError(w, ErrNotFound)
		return
	}

	var req struct {
		CompletedModuleIDs []string          `json:"completed_module_ids"`
		Notes              map[string]string `json:"notes"`
		Reflections        map[string]string `json:"reflections"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.CompletedModuleIDs) > maxAnonMigrateItems || len(req.Notes) > maxAnonMigrateItems || len(req.Reflections) > maxAnonMigrateItems {
		writeDomainError(w, ValidationError{Field: "completed_module_ids", Message: "Too many items."})
		return
	}

	if course.IsFree {
		userID := claims.UserID
		if _, err := h.repo.CreateEnrollment(r.Context(), Enrollment{UserID: userID, CourseID: courseID, EnrolledBy: &userID}); err != nil {
			writeDomainError(w, err)
			return
		}
	}

	locks, err := h.repo.moduleLocks(r.Context(), claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	for _, moduleID := range req.CompletedModuleIDs {
		if _, gated := locks[moduleID]; gated {
			continue
		}
		m, err := h.repo.GetModule(r.Context(), claims.OrgID, moduleID)
		if err != nil || m.CourseID != courseID || !clientCompletableModuleTypes[m.Type] {
			continue
		}
		if _, _, err := h.service.CompleteModule(r.Context(), claims.UserID, claims.OrgID, moduleID, courseID); err != nil {
			writeDomainError(w, err)
			return
		}
	}

	for moduleID, content := range req.Notes {
		if content == "" || len(content) > maxLessonNoteLength {
			continue
		}
		m, err := h.repo.GetModule(r.Context(), claims.OrgID, moduleID)
		if err != nil || m.CourseID != courseID {
			continue
		}

		if _, err := h.service.SaveLessonNote(r.Context(), claims.OrgID, claims.UserID, moduleID, content, "manual"); err != nil {
			continue
		}
	}

	for moduleID, response := range req.Reflections {
		if response == "" || len(response) > maxReflectionLength {
			continue
		}
		m, err := h.repo.GetModule(r.Context(), claims.OrgID, moduleID)
		if err != nil || m.CourseID != courseID {
			continue
		}
		if _, err := h.repo.UpsertReflection(r.Context(), LessonReflection{
			OrgID:    claims.OrgID,
			UserID:   claims.UserID,
			ModuleID: moduleID,
			Response: response,
		}); err != nil {
			writeDomainError(w, err)
			return
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Progress migrated."})
}
