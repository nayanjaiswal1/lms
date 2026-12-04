package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabProvisionTeamHandler struct {
	svc *gitlab.Service
}

func NewGitlabProvisionTeamHandler(svc *gitlab.Service) *GitlabProvisionTeamHandler {
	return &GitlabProvisionTeamHandler{svc: svc}
}

type gitlabProvisionTeamPayload struct {
	TeamID string `json:"team_id"`
}

func (h *GitlabProvisionTeamHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload gitlabProvisionTeamPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("handlers.gitlab_provision_team: decode payload: %w", err)
	}
	if payload.TeamID == "" {
		return fmt.Errorf("handlers.gitlab_provision_team: missing team_id")
	}
	if err := h.svc.ProvisionTeam(ctx, payload.TeamID); err != nil {
		return fmt.Errorf("handlers.gitlab_provision_team: %w", err)
	}
	return nil
}
