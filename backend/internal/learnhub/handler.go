package learnhub

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	repo *Repo
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{repo: NewRepo(pool)}
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	stats, err := h.repo.GetStats(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load Learn hub stats.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}
