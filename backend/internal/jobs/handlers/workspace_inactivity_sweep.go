package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/workspace"
)

type WorkspaceInactivitySweepHandler struct {
	svc *workspace.Service
}

func NewWorkspaceInactivitySweepHandler(svc *workspace.Service) *WorkspaceInactivitySweepHandler {
	return &WorkspaceInactivitySweepHandler{svc: svc}
}

func (h *WorkspaceInactivitySweepHandler) Handle(ctx context.Context, _ jobs.Job) error {
	sent, err := h.svc.RunInactivitySweep(ctx)
	if err != nil {
		return fmt.Errorf("handlers.workspace_inactivity_sweep: %w", err)
	}
	slog.InfoContext(ctx, "handlers.workspace_inactivity_sweep: done", "sent", sent)
	return nil
}
