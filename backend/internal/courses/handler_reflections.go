package courses

import (
	"errors"
	"net/http"
	"strings"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxReflectionLength = 4000

func (h *Handler) SubmitReflection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Response string `json:"response"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	response := strings.TrimSpace(req.Response)
	if response == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"response": "Write what you understood before submitting."})
		return
	}
	if len(response) > maxReflectionLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"response": "Keep it under 4000 characters."})
		return
	}
	ref, err := h.repo.UpsertReflection(r.Context(), LessonReflection{
		OrgID:    claims.OrgID,
		UserID:   claims.UserID,
		ModuleID: httputil.URLParam(r, "moduleID"),
		Response: response,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ref)
}

func (h *Handler) GetMyReflection(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ref, err := h.repo.GetMyReflection(r.Context(), claims.UserID, httputil.URLParam(r, "moduleID"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"response": nil})
			return
		}
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"response": ref.Response})
}
