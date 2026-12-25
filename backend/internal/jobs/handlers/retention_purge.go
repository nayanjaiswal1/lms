package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
)

type retentionStep struct {
	name                  string
	days                  int
	query                 string
	needsWindow           bool
	allowAuthEventsDelete bool
}

type RetentionPurgeHandler struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

func NewRetentionPurgeHandler(pool *pgxpool.Pool, cfg *config.Config) *RetentionPurgeHandler {
	return &RetentionPurgeHandler{pool: pool, cfg: cfg}
}

const idempotencyKeyRetentionDays = 2

const (
	finishedJobRetentionDays = 30
	deadJobRetentionDays     = 90

	productEventRetentionDays = 730
)

func retentionSteps(cfg *config.Config) []retentionStep {
	const olderThan = ` < now() - make_interval(days => $1)`
	all := []retentionStep{
		{name: "audit_logs", days: cfg.RetentionAuditDays, needsWindow: true,
			query: `DELETE FROM audit_logs WHERE source <> 'mcp' AND created_at` + olderThan},
		{name: "mcp_action_log", days: cfg.RetentionMCPActionDays, needsWindow: true,
			query: `DELETE FROM audit_logs WHERE source = 'mcp' AND created_at` + olderThan},
		{name: "auth_events", days: cfg.RetentionAuthEventsDays, needsWindow: true, allowAuthEventsDelete: true,
			query: `DELETE FROM auth_events WHERE ts` + olderThan},
		{name: "attempt_events", days: cfg.RetentionAttemptEventsDays, needsWindow: true,
			query: `DELETE FROM attempt_events WHERE created_at` + olderThan},
		{name: "xp_events", days: cfg.RetentionXPEventsDays, needsWindow: true,
			query: `DELETE FROM xp_events WHERE created_at` + olderThan},
		{name: "lab_ai_interactions", days: cfg.RetentionLabAIDays, needsWindow: true,
			query: `DELETE FROM lab_ai_interactions WHERE created_at` + olderThan},
		{name: "ai_usage_events", days: cfg.RetentionAIUsageRawDays, needsWindow: true,
			query: `DELETE FROM ai_usage_events WHERE created_at` + olderThan},
		{name: "ai_usage_daily", days: cfg.RetentionAIUsageDailyDays, needsWindow: true,
			query: `DELETE FROM ai_usage_daily WHERE day < (now() AT TIME ZONE 'UTC')::date - $1::int`},
		{name: "public_test_candidates", days: cfg.RetentionPublicCandidatesDays, needsWindow: true,
			query: `UPDATE assessment_attempts SET anonymous_identity = NULL, answers = NULL
			        WHERE user_id IS NULL AND anonymous_identity IS NOT NULL AND created_at` + olderThan},
		{name: "mcp_connections", days: cfg.RetentionMCPConnectionDays, needsWindow: true,
			query: `DELETE FROM mcp_connections
			        WHERE (status = 'revoked' AND revoked_at < now() - make_interval(days => $1))
			           OR refresh_token_expires_at < now() - make_interval(days => $1)`},
		{name: "idempotency_keys", days: idempotencyKeyRetentionDays, needsWindow: true,
			query: `DELETE FROM idempotency_keys WHERE created_at` + olderThan},

		{name: "webhook_deliveries", days: finishedJobRetentionDays, needsWindow: true,
			query: `DELETE FROM webhook_deliveries WHERE status <> 'pending' AND created_at` + olderThan},
		{name: "product_events_daily", days: productEventRetentionDays, needsWindow: true,
			query: `DELETE FROM product_events_daily WHERE day < (now() AT TIME ZONE 'UTC')::date - $1::int`},
		{name: "user_active_days", days: productEventRetentionDays, needsWindow: true,
			query: `DELETE FROM user_active_days WHERE day < (now() AT TIME ZONE 'UTC')::date - $1::int`},
		{name: "finished_jobs", days: finishedJobRetentionDays, needsWindow: true,
			query: `DELETE FROM jobs WHERE status IN ('success', 'cancelled') AND job_type <> 'cron'
			        AND (idempotency_key IS NULL OR idempotency_key LIKE 'cron:%')
			        AND updated_at` + olderThan},
		{name: "dead_jobs", days: deadJobRetentionDays, needsWindow: true,
			query: `DELETE FROM jobs WHERE status = 'dead' AND job_type <> 'cron'
			        AND (idempotency_key IS NULL OR idempotency_key LIKE 'cron:%')
			        AND updated_at` + olderThan},
		{name: "mcp_tokens", days: 1,
			query: `DELETE FROM auth_tokens WHERE purpose IN ('mcp_auth_code', 'mcp_access_token') AND expires_at < now()`},

		{name: "content_embeddings_orphans", days: 1,
			query: `DELETE FROM content_embeddings ce WHERE NOT EXISTS (
			          SELECT 1 FROM path_items WHERE ce.source_type = 'path_item' AND id = ce.source_id
			          UNION ALL SELECT 1 FROM course_modules WHERE ce.source_type = 'course_module' AND id = ce.source_id AND deleted_at IS NULL
			          UNION ALL SELECT 1 FROM concept_sections WHERE ce.source_type = 'journal_entry' AND id = ce.source_id
			          UNION ALL SELECT 1 FROM courses WHERE ce.source_type = 'course' AND id = ce.source_id)`},
	}
	steps := all[:0]
	for _, s := range all {
		if s.days > 0 {
			steps = append(steps, s)
		}
	}
	return steps
}

func (h *RetentionPurgeHandler) Handle(ctx context.Context, _ jobs.Job) error {
	var firstErr error
	for _, s := range retentionSteps(h.cfg) {
		n, err := h.run(ctx, s)
		if err != nil {
			slog.ErrorContext(ctx, "handlers.retention: purge failed", "step", s.name, "error", err)
			if firstErr == nil {
				firstErr = fmt.Errorf("handlers.retention: %s: %w", s.name, err)
			}
			continue
		}
		slog.InfoContext(ctx, "handlers.retention: purged", "step", s.name, "rows", n)
	}
	return firstErr
}

func (h *RetentionPurgeHandler) run(ctx context.Context, s retentionStep) (int64, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if s.allowAuthEventsDelete {
		if _, err := tx.Exec(ctx, `SELECT set_config('mindforge.purge_auth_events', 'on', true)`); err != nil {
			return 0, fmt.Errorf("allow purge: %w", err)
		}
	}
	args := []any{}
	if s.needsWindow {
		args = append(args, s.days)
	}
	tag, err := tx.Exec(ctx, s.query, args...)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return tag.RowsAffected(), nil
}
