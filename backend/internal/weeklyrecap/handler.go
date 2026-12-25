package weeklyrecap

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/srs"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	svc *Service
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{svc: NewService(pool)}
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, srs.PermUse))
		r.Get("/api/me/weekly-recap", h.Get)
		r.Get("/api/me/weekly-recap/export.csv", h.ExportWeek)
		r.Get("/api/me/monthly-recap", h.GetMonth)
		r.Get("/api/me/monthly-recap/export.csv", h.ExportMonth)
	})
}

func (h *Handler) week(w http.ResponseWriter, r *http.Request) (Recap, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return Recap{}, false
	}
	now := time.Now().UTC()
	key := httputil.QueryStrDef(r, "week", WeekKey(now))
	if p, err := weekPeriod(key); err != nil || p.start.After(now) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid week.")
		return Recap{}, false
	}
	recap, err := h.svc.Build(r.Context(), claims.UserID, claims.OrgID, key, now)
	return recap, buildOK(w, r, err)
}

func (h *Handler) month(w http.ResponseWriter, r *http.Request) (MonthRecap, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return MonthRecap{}, false
	}
	now := time.Now().UTC()
	key := httputil.QueryStrDef(r, "month", now.Format(monthLayout))
	if p, err := monthPeriod(key); err != nil || p.start.After(now) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid month.")
		return MonthRecap{}, false
	}
	recap, err := h.svc.BuildMonth(r.Context(), claims.UserID, claims.OrgID, key, now)
	return recap, buildOK(w, r, err)
}

func buildOK(w http.ResponseWriter, r *http.Request, err error) bool {
	if err != nil {
		slog.ErrorContext(r.Context(), "weeklyrecap: build failed", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not build the recap.")
	}
	return err == nil
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	if recap, ok := h.week(w, r); ok {
		httputil.WriteJSON(w, http.StatusOK, recap)
	}
}

func (h *Handler) GetMonth(w http.ResponseWriter, r *http.Request) {
	if recap, ok := h.month(w, r); ok {
		httputil.WriteJSON(w, http.StatusOK, recap)
	}
}

func (h *Handler) ExportWeek(w http.ResponseWriter, r *http.Request) {
	if recap, ok := h.week(w, r); ok {
		export(w, r, recap.Week, recap.Stats, recap.Streaks)
	}
}

func (h *Handler) ExportMonth(w http.ResponseWriter, r *http.Request) {
	if recap, ok := h.month(w, r); ok {
		export(w, r, recap.Month, recap.Stats, recap.Streaks)
	}
}

func export(w http.ResponseWriter, r *http.Request, key string, stats []Stat, streaks []HabitStreak) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="learning-report-%s.csv"`, key))
	if err := WriteCSV(w, key, stats, streaks); err != nil {
		slog.ErrorContext(r.Context(), "weeklyrecap: csv export failed", "error", err)
	}
}
