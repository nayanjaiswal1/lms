package handlers

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabPollSyncHandler struct {
	svc *gitlab.Service
}

func NewGitlabPollSyncHandler(svc *gitlab.Service) *GitlabPollSyncHandler {
	return &GitlabPollSyncHandler{svc: svc}
}

func (h *GitlabPollSyncHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.PollSync(ctx); err != nil {
		return fmt.Errorf("handlers.gitlab_poll_sync: %w", err)
	}
	return nil
}
