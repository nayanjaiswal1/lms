package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/workspace"
)

type WorkspaceManagerDigestHandler struct {
	svc *workspace.Service
}

func NewWorkspaceManagerDigestHandler(svc *workspace.Service) *WorkspaceManagerDigestHandler {
	return &WorkspaceManagerDigestHandler{svc: svc}
}

func (h *WorkspaceManagerDigestHandler) Handle(ctx context.Context, _ jobs.Job) error {
	sent, err := h.svc.SendDigests(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("handlers.workspace_manager_digest: %w", err)
	}
	slog.InfoContext(ctx, "handlers.workspace_manager_digest: done", "sent", sent)
	return nil
}
