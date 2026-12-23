package platformoverview

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/backuprun"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Queues struct {
	OpenTickets    int64 `json:"open_tickets"`
	OpenReports    int64 `json:"open_content_reports"`
	AccessRequests int64 `json:"pending_access_requests"`
	ChangeRequests int64 `json:"pending_change_requests"`
}

type Growth struct {
	Signups7d      int64 `json:"signups_7d"`
	Signups30d     int64 `json:"signups_30d"`
	ActiveUsers1d  int64 `json:"active_users_1d"`
	ActiveUsers7d  int64 `json:"active_users_7d"`
	ActiveUsers30d int64 `json:"active_users_30d"`
	ActiveOrgs     int64 `json:"active_orgs"`
}

type Ops struct {
	FailedJobs24h      int64      `json:"failed_jobs_24h"`
	LastBackupAt       *time.Time `json:"last_backup_at"`
	LastRestoreDrillAt *time.Time `json:"last_restore_drill_at"`
}

type Overview struct {
	Queues Queues `json:"queues"`
	Growth Growth `json:"growth"`
	Ops    *Ops   `json:"ops"`
}

func Load(ctx context.Context, pool *pgxpool.Pool, includeOps bool) (*Overview, error) {
	o := &Overview{}
	if err := pool.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM conversations WHERE kind = 'support' AND status IN ('open', 'in_progress')),
		  (SELECT COUNT(*) FROM content_reports WHERE status IN ('pending', 'reviewing')),
		  (SELECT COUNT(*) FROM access_requests WHERE status = 'pending'),
		  (SELECT COUNT(*) FROM org_change_requests WHERE status = 'pending')`,
	).Scan(&o.Queues.OpenTickets, &o.Queues.OpenReports, &o.Queues.AccessRequests, &o.Queues.ChangeRequests); err != nil {
		return nil, fmt.Errorf("platformoverview.Load: queues: %w", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE created_at > now() - interval '7 days'),
		  COUNT(*) FILTER (WHERE created_at > now() - interval '30 days'),
		  COUNT(*) FILTER (WHERE last_active_at > now() - interval '1 day'),
		  COUNT(*) FILTER (WHERE last_active_at > now() - interval '7 days'),
		  COUNT(*) FILTER (WHERE last_active_at > now() - interval '30 days'),
		  (SELECT COUNT(*) FROM organizations WHERE status = 'active')
		FROM users`,
	).Scan(&o.Growth.Signups7d, &o.Growth.Signups30d, &o.Growth.ActiveUsers1d, &o.Growth.ActiveUsers7d, &o.Growth.ActiveUsers30d, &o.Growth.ActiveOrgs); err != nil {
		return nil, fmt.Errorf("platformoverview.Load: growth: %w", err)
	}
	if !includeOps {
		return o, nil
	}
	o.Ops = &Ops{}
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM jobs WHERE status IN ('failed', 'dead') AND deleted_at IS NULL AND updated_at > now() - interval '24 hours'`,
	).Scan(&o.Ops.FailedJobs24h); err != nil {
		return nil, fmt.Errorf("platformoverview.Load: failed jobs: %w", err)
	}
	var err error
	if o.Ops.LastBackupAt, err = backuprun.LastSuccess(ctx, pool, backuprun.KindBackup); err != nil {
		return nil, fmt.Errorf("platformoverview.Load: %w", err)
	}
	if o.Ops.LastRestoreDrillAt, err = backuprun.LastSuccess(ctx, pool, backuprun.KindDrill); err != nil {
		return nil, fmt.Errorf("platformoverview.Load: %w", err)
	}
	return o, nil
}

type Router struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Router { return &Router{pool: pool} }

func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.With(apimiddleware.RequirePlatformStaff(rt.pool)).Get("/api/admin/platform/overview", rt.get)
	r.With(apimiddleware.RequirePlatformStaff(rt.pool)).Get("/api/admin/platform/queues/{kind}", rt.queue)
}

func (rt *Router) get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	owner := apimiddleware.IsPlatformSuperAdmin(r.Context(), rt.pool, claims.UserID)
	o, err := Load(r.Context(), rt.pool, owner)
	if err != nil {
		slog.ErrorContext(r.Context(), "platformoverview: load", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load the overview.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, o)
}
