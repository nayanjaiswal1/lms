package labs

import (
	"net/http"
	"strings"
	"unicode/utf8"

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
	filter := CatalogFilter{
		Kind:       strings.TrimSpace(q.Get("kind")),
		Stack:      strings.TrimSpace(q.Get("stack")),
		Category:   strings.TrimSpace(q.Get("category")),
		Difficulty: strings.TrimSpace(q.Get("difficulty")),
		Search:     strings.TrimSpace(q.Get("q")),
	}
	if utf8.RuneCountInString(filter.Search) > maxCatalogSearch {
		httputil.WriteError(w, http.StatusBadRequest, "Search text is too long.")
		return
	}
	entries, err := h.repo.ListCatalog(r.Context(), claims.OrgID, claims.UserID, filter)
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
