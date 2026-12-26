package courses

import (
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgstorage"
)

func writeVideo(w http.ResponseWriter, status int, body any, err error) {
	if orgstorage.WriteLimitError(w, err) {
		return
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, status, body)
}

func videoIDs(w http.ResponseWriter, r *http.Request, names ...string) bool {
	for _, name := range names {
		if _, err := uuid.Parse(httputil.URLParam(r, name)); err != nil {
			writeDomainError(w, ErrNotFound)
			return false
		}
	}
	return true
}

func (h *Handler) StartVideoUpload(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	var req VideoUploadRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ticket, err := h.service.StartVideoUpload(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), req)
	writeVideo(w, http.StatusCreated, ticket, err)
}

func (h *Handler) CompleteVideoUpload(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID", "uploadID") {
		return
	}
	v, err := h.service.CompleteVideoUpload(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), httputil.URLParam(r, "uploadID"))
	writeVideo(w, http.StatusOK, v, err)
}

func (h *Handler) ManageVideo(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	v, err := h.service.ManageVideo(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"))
	writeVideo(w, http.StatusOK, v, err)
}

func (h *Handler) PutCaption(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	var req struct {
		Label   string `json:"label"`
		Content string `json:"content"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	caption := VideoCaption{Language: httputil.URLParam(r, "language"), Label: req.Label}
	if err := h.service.SaveCaption(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), caption, req.Content); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteCaption(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	if err := h.service.DeleteCaption(r.Context(), claims.OrgID, httputil.URLParam(r, "moduleID"), httputil.URLParam(r, "language")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetLessonVideo(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	v, err := h.service.LessonVideo(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"))
	w.Header().Set("Cache-Control", "no-store")
	writeVideo(w, http.StatusOK, v, err)
}

func (h *Handler) GetCaption(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	body, err := h.service.CaptionBody(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"), httputil.URLParam(r, "language"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = io.WriteString(w, body)
}

func (h *Handler) RecordWatch(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !videoIDs(w, r, "moduleID") {
		return
	}
	var beat WatchBeat
	if !httputil.DecodeJSON(w, r, &beat) {
		return
	}
	state, err := h.service.RecordWatch(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"), beat)
	writeVideo(w, http.StatusOK, state, err)
}

func (h *Handler) CourseVideoDropOff(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID, ok := analyticsCourseID(w, r)
	if !ok {
		return
	}
	errs := map[string]string{}
	limit := boundedInt(r, "limit", defaultQuestionsLimit, 1, maxAnalyticsLimit, errs)
	offset := boundedInt(r, "offset", 0, 0, maxOffset, errs)
	if rejectInvalid(w, errs) {
		return
	}
	videos, total, err := h.repo.VideoDropOff(r.Context(), claims.OrgID, courseID, limit, offset)
	writeVideo(w, http.StatusOK, map[string]any{"videos": videos, "total": total, "limit": limit, "offset": offset}, err)
}
