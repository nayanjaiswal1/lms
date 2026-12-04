package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/workspace"
)

type WorkspaceDocReviewReminderHandler struct {
	svc *workspace.Service
}

func NewWorkspaceDocReviewReminderHandler(svc *workspace.Service) *WorkspaceDocReviewReminderHandler {
	return &WorkspaceDocReviewReminderHandler{svc: svc}
}

func (h *WorkspaceDocReviewReminderHandler) Handle(ctx context.Context, _ jobs.Job) error {
	sent, err := h.svc.SendDocReviewReminders(ctx)
	if err != nil {
		return fmt.Errorf("handlers.workspace_doc_review_reminder: %w", err)
	}
	slog.InfoContext(ctx, "handlers.workspace_doc_review_reminder: done", "sent", sent)
	return nil
}
