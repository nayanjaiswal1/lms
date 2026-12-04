package handlers

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

const gitlabCommitStatsBatchSize = 50

type GitlabCommitStatsHandler struct {
	svc *gitlab.Service
}

func NewGitlabCommitStatsHandler(svc *gitlab.Service) *GitlabCommitStatsHandler {
	return &GitlabCommitStatsHandler{svc: svc}
}

func (h *GitlabCommitStatsHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.FetchPendingCommitStats(ctx, gitlabCommitStatsBatchSize); err != nil {
		return fmt.Errorf("handlers.gitlab_commit_stats: %w", err)
	}
	return nil
}
