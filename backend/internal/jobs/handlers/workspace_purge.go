package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/workspace"
)

type WorkspacePurgeHandler struct {
	svc *workspace.Service
}

func NewWorkspacePurgeHandler(svc *workspace.Service) *WorkspacePurgeHandler {
	return &WorkspacePurgeHandler{svc: svc}
}

func (h *WorkspacePurgeHandler) Handle(ctx context.Context, _ jobs.Job) error {
	expired, err := h.svc.ExpireInvitedInterests(ctx)
	if err != nil {
		return fmt.Errorf("handlers.workspace_purge: expire invited interests: %w", err)
	}
	purged, err := h.svc.PurgeInterests(ctx)
	if err != nil {
		return fmt.Errorf("handlers.workspace_purge: purge interests: %w", err)
	}
	slog.InfoContext(ctx, "handlers.workspace_purge: done", "expired", expired, "purged", purged)
	return nil
}
