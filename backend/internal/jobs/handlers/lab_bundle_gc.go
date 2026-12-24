package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labs"
	"github.com/nayanjaiswal1/kit/storage"
)

const HandlerLabBundleGC = "lab.bundle_gc"

const labBundleGCGrace = 24 * time.Hour

type LabBundleGCHandler struct {
	pool  *pgxpool.Pool
	store storage.PrivateStore
}

func NewLabBundleGCHandler(pool *pgxpool.Pool, store storage.PrivateStore) *LabBundleGCHandler {
	return &LabBundleGCHandler{pool: pool, store: store}
}

func (h *LabBundleGCHandler) Handle(ctx context.Context, _ jobs.Job) error {
	rows, err := h.pool.Query(ctx, `
		SELECT r.key FROM lab_bundle_retired r
		WHERE r.retired_at < now() - make_interval(secs => $1)
		  AND NOT EXISTS (SELECT 1 FROM lab_build_variants v
		                  WHERE v.workspace_bundle_key = r.key OR v.grader_bundle_key = r.key
		                     OR v.payload->>'verify_bundle_key' = r.key)
		  AND NOT EXISTS (SELECT 1 FROM lab_block_versions bv WHERE bv.payload_key = r.key)`,
		labBundleGCGrace.Seconds())
	if err != nil {
		return fmt.Errorf("lab.bundle_gc: load retired: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("lab.bundle_gc: scan: %w", err)
	}

	deleted := 0
	for _, key := range keys {
		if !strings.HasPrefix(key, labs.BundleKeyPrefix) {
			continue
		}
		if err := h.store.Delete(ctx, key); err != nil {
			slog.Error("lab.bundle_gc: delete", "key", key, "error", err)
			continue
		}
		if _, err := h.pool.Exec(ctx, `DELETE FROM lab_bundle_retired WHERE key = $1`, key); err != nil {
			return fmt.Errorf("lab.bundle_gc: forget %s: %w", key, err)
		}
		deleted++
	}
	if deleted > 0 {
		slog.Info("lab.bundle_gc: removed retired bundles", "count", deleted)
	}
	return nil
}
