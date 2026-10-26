package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/leetcode"
)

// LeetcodeSyncHandler is the hourly fan-out half of the LeetCode auto-sync: one
// leetcode.sync_user job per account not synced for 6h (leetcode.Service.StaleAccounts).
// The idempotency key names the account's current sync state, so an account
// whose job is still queued from an earlier hour is not enqueued twice.
type LeetcodeSyncHandler struct {
	pool *pgxpool.Pool
	svc  *leetcode.Service
}

func NewLeetcodeSyncHandler(pool *pgxpool.Pool, svc *leetcode.Service) *LeetcodeSyncHandler {
	return &LeetcodeSyncHandler{pool: pool, svc: svc}
}

func (h *LeetcodeSyncHandler) Handle(ctx context.Context, _ jobs.Job) error {
	accounts, err := h.svc.StaleAccounts(ctx)
	if err != nil {
		return fmt.Errorf("handlers.leetcode_sync: %w", err)
	}
	enqueued := 0
	for _, a := range accounts {
		payload, err := json.Marshal(LeetcodeSyncUserPayload{UserID: a.UserID})
		if err != nil {
			return fmt.Errorf("handlers.leetcode_sync: marshal payload (user %s): %w", a.UserID, err)
		}
		state := "never"
		if a.LastSyncedAt != nil {
			state = a.LastSyncedAt.UTC().Format(time.RFC3339Nano)
		}
		tag, err := h.pool.Exec(ctx,
			`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
			 VALUES ($1, 'queued', $2, $3, $4)
			 ON CONFLICT (idempotency_key) DO NOTHING`,
			HandlerLeetcodeSyncUser, jobs.PriorityBackground, payload, fmt.Sprintf("leetcode_sync:%s:%s", a.UserID, state),
		)
		if err != nil {
			return fmt.Errorf("handlers.leetcode_sync: enqueue (user %s): %w", a.UserID, err)
		}
		enqueued += int(tag.RowsAffected())
	}
	slog.InfoContext(ctx, "handlers.leetcode_sync: leetcode.sync_user jobs enqueued", "enqueued", enqueued, "stale", len(accounts))
	return nil
}

// LeetcodeSyncUserPayload is the JSON payload of leetcode.sync_user jobs.
type LeetcodeSyncUserPayload struct {
	UserID string `json:"user_id"`
}

// LeetcodeSyncUserHandler syncs one account. It is capped at one running job
// (see RegisterLeetcodeSync) and holds its slot for leetcode.AutoSyncPause
// after the request, so LeetCode sees one paced client however many are queued.
type LeetcodeSyncUserHandler struct{ svc *leetcode.Service }

func (h *LeetcodeSyncUserHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p LeetcodeSyncUserPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil || p.UserID == "" {
		return fmt.Errorf("handlers.leetcode_sync_user: bad payload: %w", err)
	}
	_, err := h.svc.Sync(ctx, p.UserID)
	if errors.Is(err, leetcode.ErrNotLinked) {
		return nil // unlinked after it was queued
	}
	if err != nil {
		return fmt.Errorf("handlers.leetcode_sync_user: %w", err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(leetcode.AutoSyncPause):
	}
	return nil
}

// RegisterLeetcodeSync registers both halves of the auto-sync and caps the
// per-account job at one running instance across every worker.
func RegisterLeetcodeSync(reg *jobs.Registry, pool *pgxpool.Pool, svc *leetcode.Service) {
	reg.Register(HandlerLeetcodeSync, NewLeetcodeSyncHandler(pool, svc))
	reg.Register(HandlerLeetcodeSyncUser, &LeetcodeSyncUserHandler{svc: svc})
	reg.SetMaxConcurrent(HandlerLeetcodeSyncUser, 1)
}
