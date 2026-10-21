package labs

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/middleware"
)

// economicsWindowDays is the trailing window every lab-economics figure covers.
const economicsWindowDays = 30

// LabEconomics is the platform-wide unit-economics rollup for hosted labs.
// Money is in paise. CostPerLabHourPaise and CostPerActiveLearnerPaise are 0
// when there is no usage to divide by.
type LabEconomics struct {
	WindowDays                int     `json:"window_days"`
	HostMonthlyCostPaise      int64   `json:"host_monthly_cost_paise"`
	LabHours                  float64 `json:"lab_hours"`
	ActiveLearners            int64   `json:"active_learners"`
	CostPerLabHourPaise       int64   `json:"cost_per_lab_hour_paise"`
	CostPerActiveLearnerPaise int64   `json:"cost_per_active_learner_paise"`
	AITokens                  int64   `json:"ai_tokens"`
	AITokensPerLearner        int64   `json:"ai_tokens_per_learner"`
	PeakConcurrentSessions    int64   `json:"peak_concurrent_sessions"`
	RunningNow                int64   `json:"running_now"`
	FreePoolMax               int     `json:"free_pool_max"`
	AbuseKills                int64   `json:"abuse_kills"`
	// StartLatencyP95Seconds is p95 of started_at to running_at for hosted
	// sessions. QueueRejections counts starts turned away by the free-pool
	// cap; QueueWaitP95Seconds is p95 of first rejection to the start that
	// finally succeeded, over learners who were queued at all.
	StartLatencyP95Seconds float64 `json:"start_latency_p95_seconds"`
	QueueRejections        int64   `json:"queue_rejections"`
	QueueWaitP95Seconds    float64 `json:"queue_wait_p95_seconds"`
}

// queueRejoinWindow joins a rejection to the start it led to: a start within
// this long after the user's rejection counts as the same wait.
const queueRejoinWindow = "10 minutes"

// PlatformEconomics computes the rollup over the trailing economicsWindowDays,
// across every org. hostMonthlyCostPaise is the operator-declared fixed host
// cost; the window is one month, so it is the numerator of both cost figures.
func (r *Repo) PlatformEconomics(ctx context.Context, hostMonthlyCostPaise int64, freePoolMax int) (*LabEconomics, error) {
	e := &LabEconomics{WindowDays: economicsWindowDays, HostMonthlyCostPaise: hostMonthlyCostPaise, FreePoolMax: freePoolMax}
	var seconds int64
	if err := r.pool.QueryRow(ctx, `
		SELECT
		  COALESCE(SUM(quantity) FILTER (WHERE event_type = 'container_seconds'), 0),
		  COALESCE(SUM(quantity) FILTER (WHERE event_type = 'ai_tokens'), 0)
		FROM lab_usage_events
		WHERE recorded_at > now() - make_interval(days => $1)`, economicsWindowDays,
	).Scan(&seconds, &e.AITokens); err != nil {
		return nil, fmt.Errorf("labs.Repo.PlatformEconomics: usage totals: %w", err)
	}
	e.LabHours = float64(seconds) / 3600

	if err := r.pool.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(DISTINCT user_id) FROM lab_sessions
		    WHERE is_test = false AND started_at > now() - make_interval(days => $1)),
		  (SELECT COUNT(*) FROM lab_sessions
		    WHERE container_id IS NOT NULL AND status IN ('provisioning','running')),
		  (SELECT COUNT(*) FROM lab_abuse_flags
		    WHERE detected_at > now() - make_interval(days => $1))`, economicsWindowDays,
	).Scan(&e.ActiveLearners, &e.RunningNow, &e.AbuseKills); err != nil {
		return nil, fmt.Errorf("labs.Repo.PlatformEconomics: counts: %w", err)
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT
		  COALESCE((SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM running_at - started_at))
		            FROM lab_sessions
		            WHERE container_id IS NOT NULL AND running_at IS NOT NULL AND is_test = false
		              AND started_at > now() - make_interval(days => $1)), 0),
		  (SELECT COUNT(*) FROM lab_capacity_rejections
		    WHERE rejected_at > now() - make_interval(days => $1)),
		  COALESCE((SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY wait) FROM (
		              SELECT EXTRACT(EPOCH FROM s.started_at - MIN(q.rejected_at)) AS wait
		              FROM lab_sessions s
		              JOIN lab_capacity_rejections q ON q.user_id = s.user_id
		               AND q.rejected_at BETWEEN s.started_at - interval '`+queueRejoinWindow+`' AND s.started_at
		              WHERE s.is_test = false AND s.started_at > now() - make_interval(days => $1)
		              GROUP BY s.id, s.started_at) w), 0)`, economicsWindowDays,
	).Scan(&e.StartLatencyP95Seconds, &e.QueueRejections, &e.QueueWaitP95Seconds); err != nil {
		return nil, fmt.Errorf("labs.Repo.PlatformEconomics: latency: %w", err)
	}

	// Peak concurrency: sweep +1 at each start and -1 at each end, ordered so
	// an end at the same instant as a start frees its slot first.
	if err := r.pool.QueryRow(ctx, `
		WITH w AS (
		  SELECT started_at, COALESCE(completed_at, LEAST(expires_at, now())) AS ended_at
		  FROM lab_sessions
		  WHERE container_id IS NOT NULL AND is_test = false
		    AND started_at > now() - make_interval(days => $1)
		), ev AS (
		  SELECT started_at AS t, 1 AS d FROM w
		  UNION ALL
		  SELECT ended_at, -1 FROM w
		)
		SELECT COALESCE(MAX(c), 0) FROM (SELECT SUM(d) OVER (ORDER BY t, d) AS c FROM ev) x`, economicsWindowDays,
	).Scan(&e.PeakConcurrentSessions); err != nil {
		return nil, fmt.Errorf("labs.Repo.PlatformEconomics: peak concurrency: %w", err)
	}

	if e.LabHours > 0 {
		e.CostPerLabHourPaise = int64(float64(hostMonthlyCostPaise) / e.LabHours)
	}
	if e.ActiveLearners > 0 {
		e.CostPerActiveLearnerPaise = hostMonthlyCostPaise / e.ActiveLearners
		e.AITokensPerLearner = e.AITokens / e.ActiveLearners
	}
	return e, nil
}

// RegisterPlatformRoutes mounts the super-admin lab unit-economics endpoint.
// Platform-wide (cross-org) data, so it is gated on the platform role like
// every other platform-economics route, not an org permission.
func (h *Handler) RegisterPlatformRoutes(r chi.Router, hostMonthlyCostPaise int64, freePoolMax int) {
	r.With(middleware.RequirePlatformRole(h.pool, middleware.PlatformRoleSuperAdmin)).
		Get("/api/admin/platform/lab-economics", func(w http.ResponseWriter, req *http.Request) {
			e, err := h.repo.PlatformEconomics(req.Context(), hostMonthlyCostPaise, freePoolMax)
			if err != nil {
				writeDomainError(w, err)
				return
			}
			httputil.WriteJSON(w, http.StatusOK, e)
		})
}
