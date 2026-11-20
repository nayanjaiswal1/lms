package weeklyrecap

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/srs"
)

// Handler serves the recap page's data.
type Handler struct {
	svc *Service
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{svc: NewService(pool)}
}

// RegisterRoutes mounts GET /api/me/weekly-recap, gated on the same code as
// the Revision area the recap sends learners back to (content.srs).
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, srs.PermUse)).Get("/api/me/weekly-recap", h.Get)
}

// Get handles GET /api/me/weekly-recap?week=2026-W41 (default: the running
// week) - the caller's own week only, scoped to their active org.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	now := time.Now().UTC()
	key := r.URL.Query().Get("week")
	if key == "" {
		key = WeekKey(now)
	}
	start, err := WeekStart(key)
	if err != nil || start.After(now) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid week.")
		return
	}
	recap, err := h.svc.Build(r.Context(), claims.UserID, claims.OrgID, key, now)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to build weekly recap.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, recap)
}
