package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
)

// retentionStep is one purge statement. Statements with needsWindow take the
// age in days as $1; days == 0 disables the step. allowAuthEventsDelete lets
// the statement through the auth_events append-only trigger for its own
// transaction only.
type retentionStep struct {
	name                  string
	days                  int
	query                 string
	needsWindow           bool
	allowAuthEventsDelete bool
}

// RetentionPurgeHandler enforces the retention schedule (DPDP s.8(7)): old
// audit/event rows, public-test candidate PII and expired MCP tokens.
type RetentionPurgeHandler struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewRetentionPurgeHandler constructs a RetentionPurgeHandler.
func NewRetentionPurgeHandler(pool *pgxpool.Pool, cfg *config.Config) *RetentionPurgeHandler {
	return &RetentionPurgeHandler{pool: pool, cfg: cfg}
}

// idempotencyKeyRetentionDays bounds how long a stored Idempotency-Key
// response can be replayed; clients retry within minutes, not days.
const idempotencyKeyRetentionDays = 2

// Finished queue rows (and, by cascade, their runs). Dead jobs are kept longer
// for the admin console.
const (
	finishedJobRetentionDays = 30
	deadJobRetentionDays     = 90
)

// retentionSteps builds the enabled purge steps from cfg. Expired MCP tokens
// have no window: they are useless once past expires_at. mcp_connections
// (revoked, or refresh token expired) are kept for the audit window first.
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
		// ponytail: keyed rows other than cron firings stay, because their key is what
		// stops a one-time job from running again; add per-key windows if they pile up.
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
		// content_embeddings has no foreign key (source_id points at one of three tables), so rows whose source
		// is gone are swept here. ponytail: rows of a model no longer configured stay until their source is deleted;
		// add a model filter if EMBED_MODEL ever changes often.
		{name: "content_embeddings_orphans", days: 1,
			query: `DELETE FROM content_embeddings ce WHERE NOT EXISTS (
			          SELECT 1 FROM path_items WHERE ce.source_type = 'path_item' AND id = ce.source_id
			          UNION ALL SELECT 1 FROM course_modules WHERE ce.source_type = 'course_module' AND id = ce.source_id AND deleted_at IS NULL
			          UNION ALL SELECT 1 FROM entries WHERE ce.source_type = 'journal_entry' AND id = ce.source_id)`},
	}
	steps := all[:0]
	for _, s := range all {
		if s.days > 0 {
			steps = append(steps, s)
		}
	}
	return steps
}

// Handle runs every enabled purge step in its own transaction so one failing
// table does not block the others; the first error is returned after all ran.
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
