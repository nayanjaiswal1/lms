package orgreports

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/ratelimit"
)

// Permission gates every report route.
const Permission = "admin.view_reports"

// exportsPerHour bounds CSV exports per user: each one scans the org's learners.
const exportsPerHour = 20

// Handler serves the report routes.
type Handler struct {
	svc     *Service
	limiter *ratelimit.Limiter
}

// NewHandler builds the handler.
func NewHandler(svc *Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, limiter: limiter}
}

// RegisterRoutes mounts the org report routes under /api/org/reports.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Route("/api/org/reports", func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, Permission))
		r.Get("/options", h.options)
		r.Get("/learners", h.learners)
		r.Get("/learners/export.csv", h.exportCSV)
		r.Get("/courses/{courseID}/funnel", h.funnel)
	})
}

func parseFilter(w http.ResponseWriter, r *http.Request) (Filter, bool) {
	q := r.URL.Query()
	var f Filter
	for _, id := range []struct {
		name string
		dst  *string
	}{{"group_id", &f.GroupID}, {"course_id", &f.CourseID}} {
		v := q.Get(id.name)
		if v == "" {
			continue
		}
		if _, err := uuid.Parse(v); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid "+id.name+".")
			return Filter{}, false
		}
		*id.dst = v
	}
	for _, d := range []struct {
		name string
		dst  **time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		v := q.Get(d.name)
		if v == "" {
			continue
		}
		t, err := time.Parse(time.DateOnly, v)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid "+d.name+"; use YYYY-MM-DD.")
			return Filter{}, false
		}
		*d.dst = &t
	}
	return f, true
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, ErrBadFilter):
		httputil.WriteError(w, http.StatusBadRequest, "The end date is before the start date.")
	default:
		slog.Error("orgreports: request failed", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the report.")
	}
}

func (h *Handler) options(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Options(r.Context(), claims.OrgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, o)
}

func (h *Handler) learners(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	f, ok := parseFilter(w, r)
	if !ok {
		return
	}
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	page, err := h.svc.Learners(r.Context(), claims.OrgID, f, p)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) exportCSV(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	f, ok := parseFilter(w, r)
	if !ok {
		return
	}
	// Checked before any byte is written: a streamed 200 cannot be un-sent.
	if allowed, retry := h.limiter.Allow(r.Context(), "rl:orgreports:export:"+claims.UserID, exportsPerHour, time.Hour); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retry)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many exports. Please try again later.")
		return
	}
	if err := h.svc.validate(r.Context(), claims.OrgID, f); err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="learner-report-%s.csv"`, time.Now().UTC().Format(time.DateOnly)))
	if err := h.svc.ExportCSV(r.Context(), claims.OrgID, f, w); err != nil {
		slog.ErrorContext(r.Context(), "orgreports: csv export failed mid-stream", "org_id", claims.OrgID, "error", err)
	}
}

func (h *Handler) funnel(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := chi.URLParam(r, "courseID")
	if _, err := uuid.Parse(courseID); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid course id.")
		return
	}
	f, err := h.svc.Funnel(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, f)
}
