package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/workspace"
)

type WorkspaceAIWeeklySummaryHandler struct {
	svc *workspace.Service
}

func NewWorkspaceAIWeeklySummaryHandler(svc *workspace.Service) *WorkspaceAIWeeklySummaryHandler {
	return &WorkspaceAIWeeklySummaryHandler{svc: svc}
}

func (h *WorkspaceAIWeeklySummaryHandler) Handle(ctx context.Context, _ jobs.Job) error {
	enqueued, err := h.svc.RunWeeklySummaries(ctx)
	if err != nil {
		return fmt.Errorf("handlers.workspace_ai_weekly_summary: %w", err)
	}
	slog.InfoContext(ctx, "handlers.workspace_ai_weekly_summary: done", "enqueued", enqueued)
	return nil
}

type WorkspaceAIWeeklySummaryProjectPayload struct {
	ProjectID string `json:"project_id"`
}

type WorkspaceAIWeeklySummaryProjectHandler struct {
	svc *workspace.Service
}

func NewWorkspaceAIWeeklySummaryProjectHandler(svc *workspace.Service) *WorkspaceAIWeeklySummaryProjectHandler {
	return &WorkspaceAIWeeklySummaryProjectHandler{svc: svc}
}

func (h *WorkspaceAIWeeklySummaryProjectHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p WorkspaceAIWeeklySummaryProjectPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return fmt.Errorf("handlers.workspace_ai_weekly_summary_project: unmarshal payload: %w", err)
	}
	if p.ProjectID == "" {
		return fmt.Errorf("handlers.workspace_ai_weekly_summary_project: payload missing project_id")
	}
	if err := h.svc.ComputeWeeklySummaryForJob(ctx, p.ProjectID); err != nil {
		return fmt.Errorf("handlers.workspace_ai_weekly_summary_project: %w", err)
	}
	return nil
}
