package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabSyncMembersHandler struct {
	svc *gitlab.Service
}

func NewGitlabSyncMembersHandler(svc *gitlab.Service) *GitlabSyncMembersHandler {
	return &GitlabSyncMembersHandler{svc: svc}
}

type gitlabSyncMembersPayload struct {
	TeamID string `json:"team_id"`
}

func (h *GitlabSyncMembersHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload gitlabSyncMembersPayload
	if len(job.Payload) > 0 {
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			return fmt.Errorf("handlers.gitlab_sync_members: decode payload: %w", err)
		}
	}
	if payload.TeamID == "" {
		if err := h.svc.SyncAllPendingTeams(ctx); err != nil {
			return fmt.Errorf("handlers.gitlab_sync_members: sweep: %w", err)
		}
		return nil
	}
	if err := h.svc.SyncTeamMembers(ctx, payload.TeamID); err != nil {
		return fmt.Errorf("handlers.gitlab_sync_members: %w", err)
	}
	return nil
}
