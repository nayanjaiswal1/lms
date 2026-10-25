package revisionplan

import (
	"archive/zip"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

type Handler struct {
	service *Service
}

// Generate requests a fresh (or regenerated) revision plan for the
// authenticated student's completed course.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	plan, err := h.service.Generate(r.Context(), claims.UserID, chi.URLParam(r, "courseID"), claims.OrgID)
	if err != nil {
		if errors.Is(err, ErrCourseNotComplete) {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Complete this course before generating a revision plan.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, plan)
}

// GetMine returns the authenticated student's revision plan for a course, or
// null if they haven't requested one yet.
func (h *Handler) GetMine(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	plan, err := h.service.Get(r.Context(), claims.UserID, chi.URLParam(r, "courseID"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"plan": nil})
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"plan": plan})
}

// GetSkill downloads the learner's course data as a zipped Agent Skill for an AI assistant.
func (h *Handler) GetSkill(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	data, err := h.service.repo.SkillData(r.Context(), claims.UserID, chi.URLParam(r, "courseID"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Enrol in this course to export its revision skill.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", SkillFilename(data.Course.Slug)))
	zw := zip.NewWriter(w)
	for _, f := range RenderSkill(data, time.Now()) {
		fw, err := zw.Create(f.Path)
		if err == nil {
			_, err = fw.Write([]byte(f.Body))
		}
		if err != nil {
			return // headers are sent; a truncated zip fails to open rather than half-working
		}
	}
	_ = zw.Close()
}
