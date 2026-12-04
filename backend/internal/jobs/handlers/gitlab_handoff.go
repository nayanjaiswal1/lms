package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabHandoffHandler struct {
	svc *gitlab.Service
}

func NewGitlabHandoffHandler(svc *gitlab.Service) *GitlabHandoffHandler {
	return &GitlabHandoffHandler{svc: svc}
}

type gitlabHandoffPayload struct {
	HandoffID string `json:"handoff_id"`
}

func (h *GitlabHandoffHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload gitlabHandoffPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("handlers.gitlab_handoff: decode payload: %w", err)
	}
	if payload.HandoffID == "" {
		return fmt.Errorf("handlers.gitlab_handoff: missing handoff_id")
	}
	if err := h.svc.RunHandoff(ctx, payload.HandoffID); err != nil {
		return fmt.Errorf("handlers.gitlab_handoff: %w", err)
	}
	return nil
}
