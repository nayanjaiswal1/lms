package jobs

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/redis/go-redis/v9"
)

// HTTPHandler wires all job-management HTTP routes.
type HTTPHandler struct {
	pool *pgxpool.Pool
	rdb  *redis.Client
	cfg  *config.Config
	reg  *Registry
}

// NewHTTPHandler creates an HTTPHandler.
func NewHTTPHandler(pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config, reg *Registry) *HTTPHandler {
	return &HTTPHandler{pool: pool, rdb: rdb, cfg: cfg, reg: reg}
}

// RegisterRoutes mounts all job routes. The parent router must already have
// RequireAuth and RequireCSRF applied.
func (h *HTTPHandler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	// ── Org admin routes ─────────────────────────────────────────────────────
	r.Route("/api/orgs/{id}/jobs", func(r chi.Router) {
		r.Use(apimiddleware.RequireOrgMember(h.pool))
		r.Use(authz.RequireAnyPermission(perms, "admin.manage_org", "courses.edit"))

		r.Get("/", h.handleOrgListJobs)
		r.Get("/stats", h.handleOrgStats)
		r.Get("/{jobID}", h.handleOrgGetJob)
		r.Post("/{jobID}/cancel", h.handleOrgCancelJob)
		r.Post("/{jobID}/retry", h.handleOrgRetryJob)
		r.Patch("/{jobID}", h.handleOrgPatchJob)
	})

	// ── Super admin routes ───────────────────────────────────────────────────
	r.Route("/api/admin/jobs", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(h.pool, apimiddleware.PlatformRoleSuperAdmin))

		r.Get("/", h.handleAdminListJobs)
		r.Get("/workers", h.handleAdminListWorkers)
		r.Get("/stats", h.handleAdminStats)
		r.Get("/{jobID}", h.handleAdminGetJob)
		r.Post("/{jobID}/cancel", h.handleAdminCancelJob)
		r.Post("/{jobID}/force-retry", h.handleAdminForceRetry)
	})

	r.Route("/api/admin/orgs/{id}", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(h.pool, apimiddleware.PlatformRoleSuperAdmin))

		r.Patch("/job-quotas", h.handleAdminUpdateQuota)
		r.Post("/jobs/pause-all", h.handleAdminPauseAll)
	})
}

// ─── Org admin handlers ───────────────────────────────────────────────────────

// GET /api/orgs/{id}/jobs
func (h *HTTPHandler) handleOrgListJobs(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	filter := ListFilter{
		OrgID: &orgCtx.OrgID,
	}

	if s := r.URL.Query().Get("status"); s != "" {
		filter.Status = &s
	}
	if hnd := r.URL.Query().Get("handler"); hnd != "" {
		filter.Handler = &hnd
	}
	filter.After = r.URL.Query().Get("after")

	limit := httputil.QueryLimit(r, 20, 50)
	filter.Limit = limit

	jobs, nextCursor, err := List(r.Context(), h.pool, filter)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"jobs":        jobs,
		"next_cursor": nextCursor,
	})
}

// GET /api/orgs/{id}/jobs/{jobID}
func (h *HTTPHandler) handleOrgGetJob(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	jobID := chi.URLParam(r, "jobID")
	job, err := GetByID(r.Context(), h.pool, jobID, &orgCtx.OrgID)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	runs, err := GetRuns(r.Context(), h.pool, jobID, 20)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job":  job,
		"runs": runs,
	})
}

// POST /api/orgs/{id}/jobs/{jobID}/cancel
func (h *HTTPHandler) handleOrgCancelJob(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	jobID := chi.URLParam(r, "jobID")
	err := Cancel(r.Context(), h.pool, jobID, &orgCtx.OrgID)
	if err != nil {
		if errors.Is(err, ErrJobNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "job not found")
			return
		}
		// Cancel returns a non-sentinel error when the job is in the wrong state.
		httputil.WriteError(w, http.StatusConflict, "job cannot be cancelled in its current state")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job_id": jobID,
	})
}

// POST /api/orgs/{id}/jobs/{jobID}/retry
func (h *HTTPHandler) handleOrgRetryJob(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	jobID := chi.URLParam(r, "jobID")

	// Verify org ownership and that the job is in a retryable state.
	job, err := GetByID(r.Context(), h.pool, jobID, &orgCtx.OrgID)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	if job.Status != StatusFailed && job.Status != StatusDead {
		httputil.WriteError(w, http.StatusConflict, "job cannot be retried in its current state")
		return
	}

	if err := ForceRetry(r.Context(), h.pool, jobID); err != nil {
		if errors.Is(err, ErrJobNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "job not found")
			return
		}
		httputil.WriteError(w, http.StatusConflict, "job cannot be retried in its current state")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job_id": jobID,
	})
}

// PATCH /api/orgs/{id}/jobs/{jobID}
func (h *HTTPHandler) handleOrgPatchJob(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	jobID := chi.URLParam(r, "jobID")

	var req struct {
		Paused bool `json:"paused"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	job, err := GetByID(r.Context(), h.pool, jobID, &orgCtx.OrgID)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	if job.JobType != "cron" {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "pause/resume is only supported for cron jobs")
		return
	}

	if req.Paused {
		_, err = h.pool.Exec(r.Context(),
			`UPDATE jobs SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND org_id = $2`,
			jobID, orgCtx.OrgID,
		)
	} else {
		_, err = h.pool.Exec(r.Context(),
			`UPDATE jobs SET deleted_at = NULL, updated_at = NOW() WHERE id = $1 AND org_id = $2`,
			jobID, orgCtx.OrgID,
		)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job_id": jobID,
	})
}

// GET /api/orgs/{id}/jobs/stats
func (h *HTTPHandler) handleOrgStats(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	urlOrgID := chi.URLParam(r, "id")
	if urlOrgID != orgCtx.OrgID {
		httputil.WriteError(w, http.StatusForbidden, "Organization mismatch.")
		return
	}

	stats, err := OrgStats(r.Context(), h.pool, orgCtx.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, stats)
}

// ─── Super admin handlers ─────────────────────────────────────────────────────

// GET /api/admin/jobs
func (h *HTTPHandler) handleAdminListJobs(w http.ResponseWriter, r *http.Request) {
	filter := ListFilter{}

	if orgID := r.URL.Query().Get("org_id"); orgID != "" {
		filter.OrgID = &orgID
	}
	if s := r.URL.Query().Get("status"); s != "" {
		filter.Status = &s
	}
	if hnd := r.URL.Query().Get("handler"); hnd != "" {
		filter.Handler = &hnd
	}
	filter.After = r.URL.Query().Get("after")

	limit := httputil.QueryLimit(r, 20, 50)
	filter.Limit = limit

	jobs, nextCursor, err := List(r.Context(), h.pool, filter)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"jobs":        jobs,
		"next_cursor": nextCursor,
	})
}

// GET /api/admin/jobs/workers
func (h *HTTPHandler) handleAdminListWorkers(w http.ResponseWriter, r *http.Request) {
	workers, err := ListWorkers(r.Context(), h.rdb)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	leader, err := GetSchedulerLeader(r.Context(), h.rdb)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"workers": workers,
		"leader":  leader,
	})
}

// GET /api/admin/jobs/stats
func (h *HTTPHandler) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	perOrg, err := PlatformStats(r.Context(), h.pool)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"per_org": perOrg,
	})
}

// PATCH /api/admin/orgs/{id}/job-quotas
func (h *HTTPHandler) handleAdminUpdateQuota(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")

	var req struct {
		MaxConcurrent int `json:"max_concurrent"`
		MaxQueued     int `json:"max_queued"`
		PriorityFloor int `json:"priority_floor"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	q := Quota{
		MaxConcurrent: req.MaxConcurrent,
		MaxQueued:     req.MaxQueued,
		PriorityFloor: req.PriorityFloor,
	}
	err := h.audited(r, func(tx pgx.Tx, actorID string) (platformaudit.Entry, error) {
		before, err := GetQuota(r.Context(), tx, orgID)
		if err != nil {
			return platformaudit.Entry{}, err
		}
		if err := UpdateQuota(r.Context(), tx, orgID, q); err != nil {
			return platformaudit.Entry{}, err
		}
		return platformaudit.Entry{ActorID: actorID, Action: "job_quota.updated", TargetType: platformaudit.TargetOrg, TargetID: orgID, Before: before, After: q}, nil
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"org_id": orgID,
	})
}

// POST /api/admin/orgs/{id}/jobs/pause-all
func (h *HTTPHandler) handleAdminPauseAll(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "id")

	var cancelled int64
	err := h.audited(r, func(tx pgx.Tx, actorID string) (platformaudit.Entry, error) {
		tag, err := tx.Exec(r.Context(),
			`UPDATE jobs
			 SET status = 'cancelled', updated_at = NOW()
			 WHERE org_id = $1
			   AND status IN ('pending', 'queued')
			   AND deleted_at IS NULL`,
			orgID,
		)
		if err != nil {
			return platformaudit.Entry{}, err
		}
		cancelled = tag.RowsAffected()
		return platformaudit.Entry{ActorID: actorID, Action: "jobs.paused_all", TargetType: platformaudit.TargetOrg, TargetID: orgID, After: map[string]int64{"cancelled": cancelled}}, nil
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"cancelled": cancelled,
	})
}

// POST /api/admin/jobs/{jobID}/force-retry
func (h *HTTPHandler) handleAdminForceRetry(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")

	err := h.audited(r, func(tx pgx.Tx, actorID string) (platformaudit.Entry, error) {
		if err := ForceRetry(r.Context(), tx, jobID); err != nil {
			return platformaudit.Entry{}, err
		}
		return platformaudit.Entry{ActorID: actorID, Action: "job.force_retried", TargetType: platformaudit.TargetJob, TargetID: jobID, After: map[string]string{"status": "queued"}}, nil
	})
	if err != nil {
		if errors.Is(err, ErrJobNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "job not found")
			return
		}
		httputil.WriteError(w, http.StatusConflict, "job cannot be retried in its current state")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job_id": jobID,
	})
}

// GET /api/admin/jobs/{jobID}
func (h *HTTPHandler) handleAdminGetJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")

	job, err := GetByID(r.Context(), h.pool, jobID, nil)
	if err != nil {
		code, msg := mapError(err)
		httputil.WriteError(w, code, msg)
		return
	}

	runs, err := GetRuns(r.Context(), h.pool, jobID, 20)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job":  job,
		"runs": runs,
	})
}

// POST /api/admin/jobs/{jobID}/cancel
func (h *HTTPHandler) handleAdminCancelJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")

	err := h.audited(r, func(tx pgx.Tx, actorID string) (platformaudit.Entry, error) {
		if err := Cancel(r.Context(), tx, jobID, nil); err != nil {
			return platformaudit.Entry{}, err
		}
		return platformaudit.Entry{ActorID: actorID, Action: "job.cancelled", TargetType: platformaudit.TargetJob, TargetID: jobID, After: map[string]string{"status": "cancelled"}}, nil
	})
	if err != nil {
		if errors.Is(err, ErrJobNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "job not found")
			return
		}
		httputil.WriteError(w, http.StatusConflict, "job cannot be cancelled in its current state")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"job_id": jobID,
	})
}

// ─── error mapping ────────────────────────────────────────────────────────────

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, ErrJobNotFound):
		return http.StatusNotFound, "job not found"
	case errors.Is(err, ErrQuotaExceeded):
		return http.StatusTooManyRequests, "org job quota exceeded"
	case errors.Is(err, ErrUnknownHandler):
		return http.StatusBadRequest, "unknown job handler"
	case errors.Is(err, ErrDuplicateKey):
		return http.StatusOK, ""
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

// audited runs a platform-admin job mutation and its platform audit row in one
// transaction. fn returns the audit entry to record once the change succeeded;
// any error rolls everything back and is returned unchanged.
func (h *HTTPHandler) audited(r *http.Request, fn func(tx pgx.Tx, actorID string) (platformaudit.Entry, error)) error {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		return errors.New("jobs: audited: no claims on an authenticated route")
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		return fmt.Errorf("jobs: audited: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	entry, err := fn(tx, claims.UserID)
	if err != nil {
		return err
	}
	if err := platformaudit.Record(r.Context(), tx, entry); err != nil {
		return fmt.Errorf("jobs: audited: %w", err)
	}
	if err := tx.Commit(r.Context()); err != nil {
		return fmt.Errorf("jobs: audited: commit: %w", err)
	}
	return nil
}
