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
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const Permission = "admin.view_reports"

const exportsPerHour = 20

type Handler struct {
	svc     *Service
	limiter *ratelimit.Limiter
}

func NewHandler(svc *Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, limiter: limiter}
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.Route("/api/org/reports", func(r chi.Router) {
		r.Use(authz.RequirePermission(authzSvc, Permission))
		r.Get("/options", h.options)
		r.Get("/learners", h.learners)
		r.Get("/learners/export.csv", h.exportCSV)
		r.Get("/courses/{courseID}/funnel", h.funnel)
		r.Get("/engagement", h.engagement)
		r.Get("/revenue/export.csv", h.exportRevenue)
		r.Get("/performance", h.performance)
		r.Get("/skills", h.skills)
		r.Get("/skills/export.csv", h.exportSkills)
	})
	r.With(authz.RequirePermission(authzSvc, practice.PermUse)).Get("/api/me/skill-progress", h.mySkills)
	r.Get("/api/me/earnings/courses", h.myRevenue)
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
	case errors.Is(err, ErrBadCursor):
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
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
	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)
	page, err := h.svc.Learners(r.Context(), claims.OrgID, f, r.URL.Query().Get("cursor"), limit)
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

	if !h.allowExport(w, r, claims.UserID) {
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

func (h *Handler) allowExport(w http.ResponseWriter, r *http.Request, userID string) bool {
	allowed, retry := h.limiter.Allow(r.Context(), "rl:orgreports:export:"+userID, exportsPerHour, time.Hour)
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retry)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many exports. Please try again later.")
	}
	return allowed
}

func trendDays(r *http.Request) int {
	return min(max(httputil.QueryInt(r, "days", DefaultTrendDays), MinTrendDays), MaxTrendDays)
}

func (h *Handler) engagement(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	e, err := h.svc.Engagement(r.Context(), claims.OrgID, time.Now(), trendDays(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, e)
}

func (h *Handler) performance(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	now := time.Now()
	p, err := h.svc.Performance(r.Context(), claims.OrgID, now.AddDate(0, 0, -trendDays(r)), now)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) myRevenue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	now := time.Now().UTC()
	rows, err := h.svc.InstructorRevenue(r.Context(), claims.OrgID, claims.UserID, now.AddDate(0, 0, 1-trendDays(r)), now)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (h *Handler) exportRevenue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.allowExport(w, r, claims.UserID) {
		return
	}
	now := time.Now().UTC()
	rows, err := h.svc.Revenue(r.Context(), claims.OrgID, now.AddDate(0, 0, 1-trendDays(r)), now)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="revenue-%s.csv"`, now.Format(time.DateOnly)))
	if err := WriteRevenueCSV(w, rows); err != nil {
		slog.ErrorContext(r.Context(), "orgreports: revenue csv", "org_id", claims.OrgID, "error", err)
	}
}

func skillMonths(r *http.Request) int {
	return min(max(httputil.QueryInt(r, "months", DefaultSkillMonths), MinSkillMonths), MaxSkillMonths)
}

func parseSkillFilter(w http.ResponseWriter, r *http.Request) (SkillFilter, bool) {
	q := r.URL.Query()
	f := SkillFilter{GroupID: q.Get("group_id"), UserID: q.Get("user_id"), Months: skillMonths(r)}
	for name, id := range map[string]string{"group_id": f.GroupID, "user_id": f.UserID} {
		if id != "" && uuid.Validate(id) != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid "+name+".")
			return SkillFilter{}, false
		}
	}
	return f, true
}

func (h *Handler) skills(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	f, ok := parseSkillFilter(w, r)
	if !ok {
		return
	}
	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)
	page, err := h.svc.OrgSkills(r.Context(), claims.OrgID, f, r.URL.Query().Get("cursor"), limit, time.Now())
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) mySkills(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)
	page, err := h.svc.MySkills(r.Context(), claims.OrgID, claims.UserID, skillMonths(r), r.URL.Query().Get("cursor"), limit, time.Now())
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) exportSkills(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	f, ok := parseSkillFilter(w, r)
	if !ok || !h.allowExport(w, r, claims.UserID) {
		return
	}
	now := time.Now().UTC()
	started := false
	err := WriteSkillsCSV(w, func(cursor string) (SkillPage, error) {
		page, err := h.svc.OrgSkills(r.Context(), claims.OrgID, f, cursor, pagination.MaxLimit, now)
		if err == nil && !started {
			started = true
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="skill-progress-%s.csv"`, now.Format(time.DateOnly)))
		}
		return page, err
	})
	switch {
	case err != nil && !started:
		writeErr(w, err)
	case err != nil:
		slog.ErrorContext(r.Context(), "orgreports: skills csv export failed mid-stream", "org_id", claims.OrgID, "error", err)
	}
}
