package handlers

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabDeadlineSnapshotHandler struct {
	svc *gitlab.Service
}

func NewGitlabDeadlineSnapshotHandler(svc *gitlab.Service) *GitlabDeadlineSnapshotHandler {
	return &GitlabDeadlineSnapshotHandler{svc: svc}
}

func (h *GitlabDeadlineSnapshotHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.SnapshotDueCheckpoints(ctx); err != nil {
		return fmt.Errorf("handlers.gitlab_deadline_snapshot: %w", err)
	}
	return nil
}
