package orgdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/storage"
)

// exportKey is deterministic, so a re-run overwrites the same object instead of leaking a second one.
func exportKey(orgID, exportID string) string {
	return "org-exports/" + orgID + "/" + exportID + ".zip"
}

// ExportHandler builds one org export (HandlerExport).
type ExportHandler struct {
	pool  *pgxpool.Pool
	store storage.PrivateStore
}

// NewExportHandler builds the handler.
func NewExportHandler(pool *pgxpool.Pool, store storage.PrivateStore) *ExportHandler {
	return &ExportHandler{pool: pool, store: store}
}

// Handle is idempotent: a job whose export is already ready, failed or expired
// does nothing, and one interrupted mid-build starts over onto the same object.
func (h *ExportHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p exportPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil || p.ExportID == "" || p.OrgID == "" {
		return fmt.Errorf("orgdata: bad export payload: %v", err)
	}
	var claimed string
	err := h.pool.QueryRow(ctx,
		`UPDATE org_data_exports SET status = 'running'
		 WHERE id = $1 AND org_id = $2 AND status IN ('queued', 'running') RETURNING id`, p.ExportID, p.OrgID,
	).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("orgdata: claim export: %w", err)
	}

	size, key, err := h.buildAndStore(ctx, p)
	if err != nil {
		return err
	}
	if _, err := h.pool.Exec(ctx,
		`UPDATE org_data_exports SET status = 'ready', storage_key = $3, size_bytes = $4, error = NULL,
		        completed_at = now(), expires_at = now() + make_interval(secs => $5)
		 WHERE id = $1 AND org_id = $2 AND status = 'running'`,
		p.ExportID, p.OrgID, key, size, DownloadTTL.Seconds()); err != nil {
		return fmt.Errorf("orgdata: mark export ready: %w", err)
	}
	return nil
}

// buildAndStore spools the zip to a temp file (an org's export can be large)
// and uploads it.
func (h *ExportHandler) buildAndStore(ctx context.Context, p exportPayload) (int64, string, error) {
	f, err := os.CreateTemp("", "org-export-*.zip")
	if err != nil {
		return 0, "", fmt.Errorf("orgdata: temp file: %w", err)
	}
	defer func() { _ = f.Close(); _ = os.Remove(f.Name()) }()

	if _, err := Build(ctx, h.pool, p.OrgID, f); err != nil {
		return 0, "", err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, "", fmt.Errorf("orgdata: measure export: %w", err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, "", fmt.Errorf("orgdata: rewind export: %w", err)
	}
	key := exportKey(p.OrgID, p.ExportID)
	if err := h.store.Upload(ctx, key, "application/zip", f, size); err != nil {
		return 0, "", fmt.Errorf("orgdata: upload export: %w", err)
	}
	return size, key, nil
}

// MarkFailedHook is the dead-letter hook: once retries are spent the export
// shows as failed so the owner can ask again.
func MarkFailedHook(pool *pgxpool.Pool) jobs.DeadLetterHook {
	return func(ctx context.Context, job jobs.Job) {
		var p exportPayload
		if err := json.Unmarshal(job.Payload, &p); err != nil || p.ExportID == "" {
			return
		}
		msg := "the export could not be built"
		if job.LastError != nil {
			msg = *job.LastError
		}
		if _, err := pool.Exec(ctx,
			`UPDATE org_data_exports SET status = 'failed', error = $3, completed_at = now()
			 WHERE id = $1 AND org_id = $2 AND status IN ('queued', 'running')`, p.ExportID, p.OrgID, msg); err != nil {
			slog.ErrorContext(ctx, "orgdata: mark export failed", "export_id", p.ExportID, "error", err)
		}
	}
}

// retentionBatch bounds one delete so a large backlog never holds a long lock.
const retentionBatch = 10000

// HousekeepingHandler expires old exports and applies every org's retention
// setting (HandlerHousekeeping, daily).
type HousekeepingHandler struct {
	pool  *pgxpool.Pool
	store storage.PrivateStore
}

// NewHousekeepingHandler builds the handler.
func NewHousekeepingHandler(pool *pgxpool.Pool, store storage.PrivateStore) *HousekeepingHandler {
	return &HousekeepingHandler{pool: pool, store: store}
}

// Handle runs both sweeps; the first error is returned after both ran. Every
// step only removes what is already past its window, so a re-run is harmless.
func (h *HousekeepingHandler) Handle(ctx context.Context, _ jobs.Job) error {
	errExp := h.expireExports(ctx)
	errRet := h.applyRetention(ctx)
	return errors.Join(errExp, errRet)
}

func (h *HousekeepingHandler) expireExports(ctx context.Context) error {
	rows, err := h.pool.Query(ctx,
		`SELECT id, storage_key FROM org_data_exports
		 WHERE status = 'ready' AND expires_at <= now() ORDER BY expires_at LIMIT 500`)
	if err != nil {
		return fmt.Errorf("orgdata: find expired exports: %w", err)
	}
	type expired struct{ id, key string }
	var due []expired
	for rows.Next() {
		var e expired
		if err := rows.Scan(&e.id, &e.key); err != nil {
			rows.Close()
			return fmt.Errorf("orgdata: scan expired export: %w", err)
		}
		due = append(due, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("orgdata: read expired exports: %w", err)
	}

	var errs []error
	for _, e := range due {
		// Object first: if the update then fails, the next run deletes again (a missing key is not an error).
		if err := h.store.Delete(ctx, e.key); err != nil {
			errs = append(errs, fmt.Errorf("orgdata: delete export file: %w", err))
			continue
		}
		if _, err := h.pool.Exec(ctx,
			`UPDATE org_data_exports SET status = 'expired', storage_key = NULL WHERE id = $1 AND status = 'ready'`, e.id); err != nil {
			errs = append(errs, fmt.Errorf("orgdata: mark export expired: %w", err))
		}
	}
	return errors.Join(errs...)
}

func (h *HousekeepingHandler) applyRetention(ctx context.Context) error {
	rows, err := h.pool.Query(ctx, `SELECT org_id::text, history_days FROM org_retention WHERE history_days IS NOT NULL`)
	if err != nil {
		return fmt.Errorf("orgdata: list retention settings: %w", err)
	}
	type setting struct {
		org  string
		days int
	}
	var all []setting
	for rows.Next() {
		var s setting
		if err := rows.Scan(&s.org, &s.days); err != nil {
			rows.Close()
			return fmt.Errorf("orgdata: scan retention setting: %w", err)
		}
		all = append(all, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("orgdata: read retention settings: %w", err)
	}

	var errs []error
	for _, s := range all {
		n, err := PurgeHistory(ctx, h.pool, s.org, s.days)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if n > 0 {
			slog.InfoContext(ctx, "orgdata: purged history", "org_id", s.org, "days", s.days, "rows", n)
		}
	}
	return errors.Join(errs...)
}

// PurgeHistory deletes orgID's activity (xp_events) and attempt-event rows
// older than days, in batches, and returns how many rows went. Attempt results
// (scores, pass/fail) are not history and are never touched.
func PurgeHistory(ctx context.Context, pool *pgxpool.Pool, orgID string, days int) (int64, error) {
	queries := []string{
		`DELETE FROM xp_events WHERE id IN (
		   SELECT id FROM xp_events WHERE org_id = $1 AND created_at < now() - make_interval(days => $2) LIMIT $3)`,
		`DELETE FROM attempt_events WHERE id IN (
		   SELECT ae.id FROM attempt_events ae JOIN assessment_attempts a ON a.id = ae.attempt_id
		   WHERE a.org_id = $1 AND ae.created_at < now() - make_interval(days => $2) LIMIT $3)`,
	}
	var total int64
	for _, q := range queries {
		for {
			tag, err := pool.Exec(ctx, q, orgID, days, retentionBatch)
			if err != nil {
				return total, fmt.Errorf("orgdata: purge history for org %s: %w", orgID, err)
			}
			total += tag.RowsAffected()
			if tag.RowsAffected() < retentionBatch {
				break
			}
		}
	}
	return total, nil
}
