package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/leetcode"
)

// LeetcodeSyncHandler is the hourly auto-sync of linked LeetCode accounts (leetcode.Service.SyncStale).
type LeetcodeSyncHandler struct{ svc *leetcode.Service }

func NewLeetcodeSyncHandler(svc *leetcode.Service) *LeetcodeSyncHandler {
	return &LeetcodeSyncHandler{svc: svc}
}

func (h *LeetcodeSyncHandler) Handle(ctx context.Context, _ jobs.Job) error {
	synced, err := h.svc.SyncStale(ctx)
	if err != nil {
		return fmt.Errorf("handlers.leetcode_sync: %w", err)
	}
	slog.InfoContext(ctx, "handlers.leetcode_sync: accounts synced", "synced", synced)
	return nil
}
