package courses

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

// maxRevisionContentBytes bounds the stored document (images and PDFs are links, so text stays small).
const maxRevisionContentBytes = 1 << 20

// validRevisionContent requires a TipTap document: a JSON object of type "doc", within the size cap.
func validRevisionContent(raw json.RawMessage) string {
	if len(raw) > maxRevisionContentBytes {
		return "Keep the revision content under 1 MB."
	}
	var doc struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || doc.Type != "doc" {
		return "Content must be a document."
	}
	return ""
}

// GetRevisionContent handles GET /api/courses/{courseID}/revision-content.
// Enrolled learners and course staff read it; 404 means nothing written yet.
func (h *Handler) GetRevisionContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	allowed, err := h.repo.IsEnrolled(r.Context(), claims.UserID, courseID)
	if err == nil && !allowed {
		allowed, err = h.repo.IsOrgStaff(r.Context(), claims.OrgID, claims.UserID)
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "Enroll in this course to see its revision content.")
		return
	}
	rc, err := h.repo.GetRevisionContent(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rc)
}

// PutRevisionContent handles PUT /api/courses/{courseID}/revision-content (courses.edit).
func (h *Handler) PutRevisionContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRevisionContentBytes+4096)
	var req struct {
		Content json.RawMessage `json:"content"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if msg := validRevisionContent(req.Content); msg != "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"content": msg})
		return
	}
	rc, err := h.repo.PutRevisionContent(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"), claims.UserID, req.Content)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Course not found.")
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rc)
}
