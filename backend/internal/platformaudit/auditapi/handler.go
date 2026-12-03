// Package auditapi serves the platform audit-log viewer. It is split from
// platformaudit (the writer every package imports) because it depends on the
// auth middleware, which would otherwise make an import cycle.
package auditapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool" //nolint:staticcheck // shared pool type

	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/platformaudit"
)

// maxFilterLen bounds free-text filters so a request cannot ship a huge string to the DB.
const maxFilterLen = 120

// Router serves the platform audit-log viewer.
type Router struct {
	pool *pgxpool.Pool
	repo *platformaudit.Repo
}

func New(pool *pgxpool.Pool) *Router { return &Router{pool: pool, repo: platformaudit.NewRepo(pool)} }

// RegisterPlatformRoutes mounts the viewer. Owner-only: the log records staff
// actions, so staff do not get to read (or be the only reviewers of) it.
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/audit-log", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/", rt.list)
		r.Get("/actions", rt.actions)
	})
}

func (rt *Router) list(w http.ResponseWriter, r *http.Request) {
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	f, msg := parseFilter(r)
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	page, err := rt.repo.List(r.Context(), f, p)
	if err != nil {
		slog.ErrorContext(r.Context(), "platformaudit: list", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the audit log.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) actions(w http.ResponseWriter, r *http.Request) {
	actions, err := rt.repo.Actions(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "platformaudit: actions", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the audit log.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"actions": actions})
}

// parseFilter validates the query at the boundary; the second result is a
// client-facing message when a parameter is malformed.
func parseFilter(r *http.Request) (platformaudit.Filter, string) {
	f := platformaudit.Filter{
		ActorID:    httputil.QueryStr(r, "actor"),
		Action:     httputil.QueryStr(r, "action"),
		TargetType: httputil.QueryStr(r, "target_type"),
		TargetID:   httputil.QueryStr(r, "target_id"),
	}
	if f.ActorID != "" {
		if _, err := uuid.Parse(f.ActorID); err != nil {
			return f, "Invalid actor."
		}
	}
	for _, s := range []string{f.Action, f.TargetType, f.TargetID} {
		if len(s) > maxFilterLen {
			return f, "Filter too long."
		}
	}
	var err error
	if f.From, err = parseDate(httputil.QueryStr(r, "from")); err != nil {
		return f, "Invalid from date."
	}
	to, err := parseDate(httputil.QueryStr(r, "to"))
	if err != nil {
		return f, "Invalid to date."
	}
	if to != nil { // the "to" day is inclusive for the caller
		end := to.AddDate(0, 0, 1)
		f.To = &end
	}
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return f, "from must be before to."
	}
	return f, ""
}

func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil, errors.New("bad date")
	}
	return &t, nil
}
