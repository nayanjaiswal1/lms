package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

const gitlabTokenRefreshWindow = 30 * time.Minute

type GitlabTokenRefreshHandler struct {
	svc *gitlab.Service
}

func NewGitlabTokenRefreshHandler(svc *gitlab.Service) *GitlabTokenRefreshHandler {
	return &GitlabTokenRefreshHandler{svc: svc}
}

func (h *GitlabTokenRefreshHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.RefreshExpiringTokens(ctx, gitlabTokenRefreshWindow); err != nil {
		return fmt.Errorf("handlers.gitlab_token_refresh: %w", err)
	}
	return nil
}
