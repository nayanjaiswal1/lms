package courses

import (
	"errors"
	"net/http"
	"strings"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxLessonNoteLength = 20000

func (h *Handler) SaveLessonNote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Content string `json:"content"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"content": "Write something before saving."})
		return
	}
	if len(content) > maxLessonNoteLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"content": "Keep it under 20,000 characters."})
		return
	}
	note, err := h.service.SaveLessonNote(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"), content, "manual")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, note)
}

func (h *Handler) GetMyLessonNote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	note, err := h.service.GetMyLessonNote(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"content": nil})
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"content": note.Content, "source": note.Source})
}

func (h *Handler) DeleteLessonNote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	err := h.repo.DeleteLessonNote(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "moduleID"))
	if err != nil && !errors.Is(err, ErrNotFound) {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
