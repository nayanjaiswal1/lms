package labs

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) HandleListFiles(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	entries, err := h.service.ListFiles(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, entries)
}

func (h *Handler) HandleReadFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")
	path := r.URL.Query().Get("path")

	content, err := h.service.ReadFile(r.Context(), sessionID, claims.UserID, path)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"content": content})
}

func (h *Handler) HandleWriteFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	r.Body = http.MaxBytesReader(w, r.Body, MaxWriteFileBytes+1024)

	var body struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}

	if err := h.service.WriteFile(r.Context(), sessionID, claims.UserID, body.Path, body.Content); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) HandleCreateDirectory(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	var body struct {
		Path string `json:"path"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}

	if err := h.service.CreateDirectory(r.Context(), sessionID, claims.UserID, body.Path); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) HandleRenameFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	var body struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}

	if err := h.service.RenameFile(r.Context(), sessionID, claims.UserID, body.From, body.To); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) HandleDeleteFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")
	path := r.URL.Query().Get("path")

	if err := h.service.DeleteFile(r.Context(), sessionID, claims.UserID, path); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleValidateFile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	var body struct {
		Path string `json:"path"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}

	result, err := h.service.ValidateFile(r.Context(), sessionID, claims.UserID, body.Path)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) HandleGetResources(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	resources, err := h.service.GetResources(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resources)
}
