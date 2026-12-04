package labs

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) HandleCatalog(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	entries, err := h.repo.ListCatalog(r.Context(), claims.OrgID, claims.UserID,
		strings.TrimSpace(q.Get("kind")), strings.TrimSpace(q.Get("stack")),
		strings.TrimSpace(q.Get("category")), strings.TrimSpace(q.Get("difficulty")))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, entries)
}

func (h *Handler) HandleDebrief(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := h.service.GetDebrief(r.Context(), chi.URLParam(r, "sessionID"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) HandleWriteupReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	out, err := h.service.ReviewWriteup(r.Context(), chi.URLParam(r, "sessionID"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}
