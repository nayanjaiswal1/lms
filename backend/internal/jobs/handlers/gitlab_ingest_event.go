package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabIngestEventHandler struct {
	svc *gitlab.Service
}

func NewGitlabIngestEventHandler(svc *gitlab.Service) *GitlabIngestEventHandler {
	return &GitlabIngestEventHandler{svc: svc}
}

type gitlabIngestEventPayload struct {
	EventID string `json:"event_id"`
}

func (h *GitlabIngestEventHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload gitlabIngestEventPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("handlers.gitlab_ingest_event: decode payload: %w", err)
	}
	if payload.EventID == "" {
		return fmt.Errorf("handlers.gitlab_ingest_event: missing event_id")
	}
	if err := h.svc.IngestEvent(ctx, payload.EventID); err != nil {
		return fmt.Errorf("handlers.gitlab_ingest_event: %w", err)
	}
	return nil
}
