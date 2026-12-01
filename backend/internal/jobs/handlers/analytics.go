package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
)

// pgErrUndefinedTable is the PostgreSQL error code for "relation does not exist".
const pgErrUndefinedTable = "42P01"

// AnalyticsHandler implements jobs.Handler for HandlerAnalytics jobs.
type AnalyticsHandler struct {
	pool *pgxpool.Pool
}

// NewAnalyticsHandler constructs an AnalyticsHandler.
func NewAnalyticsHandler(pool *pgxpool.Pool) *AnalyticsHandler {
	return &AnalyticsHandler{pool: pool}
}

// Handle runs the periodic cleanup pass.
func (h *AnalyticsHandler) Handle(ctx context.Context, _ jobs.Job) error {
	return h.runCleanup(ctx)
}

// runCleanup deletes expired rows from the auth token tables.
// Each table runs in its own independent transaction so that a 42P01 error
// (table does not exist) on one table does not abort the others — PostgreSQL
// marks the whole transaction as aborted on any error, so we cannot share a
// transaction across tables when some may be missing.
func (h *AnalyticsHandler) runCleanup(ctx context.Context) error {
	type cleanupStep struct {
		table string
		query string
	}

	steps := []cleanupStep{
		{
			table: "jti_blocklist",
			query: `DELETE FROM jti_blocklist WHERE expires_at < NOW()`,
		},
		{
			table: "refresh_tokens",
			query: `DELETE FROM refresh_tokens WHERE expires_at < NOW()`,
		},
		{
			table: "captures (stale processing)",
			query: `UPDATE captures SET status = 'failed', processed_at = NOW(),
				error_message = 'Processing was interrupted. You can retry from the inbox.'
				WHERE status = 'processing' AND COALESCE(claimed_at, created_at) < NOW() - INTERVAL '15 minutes'`,
		},
		{
			table: "device_accounts",
			query: `DELETE FROM device_accounts d WHERE NOT EXISTS (
				SELECT 1 FROM refresh_tokens t
				WHERE t.family_id = d.family_id AND t.revoked_at IS NULL AND t.expires_at > NOW())`,
		},
		{
			table: "auth_tokens (email_verify)",
			query: `DELETE FROM auth_tokens WHERE purpose = 'email_verify' AND expires_at < NOW() AND consumed_at IS NOT NULL`,
		},
		{
			table: "auth_tokens (oauth_exchange)",
			query: `DELETE FROM auth_tokens WHERE purpose = 'oauth_exchange' AND expires_at < NOW()`,
		},
	}

	for _, step := range steps {
		deleted, err := h.cleanupTable(ctx, step.query)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgErrUndefinedTable {
				slog.WarnContext(ctx, "handlers.analytics: cleanup table does not exist, skipping",
					"table", step.table)
				continue
			}
			return fmt.Errorf("handlers.analytics: cleanup %s: %w", step.table, err)
		}
		slog.InfoContext(ctx, "handlers.analytics: cleanup",
			"table", step.table,
			"rows_deleted", deleted)
	}

	return nil
}

// cleanupTable runs a single DELETE in its own transaction and returns the row count.
func (h *AnalyticsHandler) cleanupTable(ctx context.Context, query string) (int64, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, query)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return tag.RowsAffected(), nil
}
