package handlers

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/testdb"
)

// Old finished jobs go; recent ones and one-time idempotency keys stay.
func TestRetentionPurgesOnlyOldFinishedJobs(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO jobs (handler, status, idempotency_key, updated_at) VALUES
		 ('gone.plain', 'success', NULL, now() - interval '40 days'),
		 ('gone.cron', 'success', 'cron:x:1', now() - interval '40 days'),
		 ('kept.once', 'success', 'backfill-once', now() - interval '40 days'),
		 ('kept.recent', 'success', NULL, now()),
		 ('kept.dead', 'dead', NULL, now() - interval '40 days'),
		 ('kept.queued', 'queued', NULL, now() - interval '40 days')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	h := NewRetentionPurgeHandler(pool, &config.Config{})
	for _, name := range []string{"finished_jobs", "dead_jobs"} {
		if _, err := h.run(ctx, findRetentionStep(t, &config.Config{}, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var left string
	if err := pool.QueryRow(ctx, `SELECT string_agg(handler, ',' ORDER BY handler) FROM jobs WHERE handler ~ '^(gone|kept)'`).Scan(&left); err != nil {
		t.Fatalf("read: %v", err)
	}
	if left != "kept.dead,kept.once,kept.queued,kept.recent" {
		t.Fatalf("left = %s", left)
	}
}

// Raw AI usage rows and daily rollups are purged on their own windows.
func TestRetentionPurgesAIUsageOnItsWindows(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		INSERT INTO ai_usage_events (created_at, provider, model, feature, outcome) VALUES
		 (now() - interval '40 days', 'p', 'm', 'old', 'ok'), (now(), 'p', 'm', 'new', 'ok');
		INSERT INTO ai_usage_daily (day, model, feature) VALUES
		 ((now() AT TIME ZONE 'UTC')::date - 800, 'm', 'old'), ((now() AT TIME ZONE 'UTC')::date - 40, 'm', 'kept')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg := &config.Config{RetentionAIUsageRawDays: 30, RetentionAIUsageDailyDays: 730}
	h := NewRetentionPurgeHandler(pool, cfg)
	for _, name := range []string{"ai_usage_events", "ai_usage_daily"} {
		if _, err := h.run(ctx, findRetentionStep(t, cfg, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var raw, daily string
	if err := pool.QueryRow(ctx, `SELECT (SELECT string_agg(feature, ',') FROM ai_usage_events), (SELECT string_agg(feature, ',') FROM ai_usage_daily)`).Scan(&raw, &daily); err != nil {
		t.Fatalf("read: %v", err)
	}
	if raw != "new" || daily != "kept" {
		t.Fatalf("raw=%q daily=%q, want new/kept", raw, daily)
	}
}
