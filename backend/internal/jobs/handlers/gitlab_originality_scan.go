package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
)

type GitlabOriginalityScanHandler struct {
	svc *gitlab.Service
}

func NewGitlabOriginalityScanHandler(svc *gitlab.Service) *GitlabOriginalityScanHandler {
	return &GitlabOriginalityScanHandler{svc: svc}
}

type gitlabOriginalityScanPayload struct {
	ReportID string `json:"report_id"`
}

func (h *GitlabOriginalityScanHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload gitlabOriginalityScanPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("handlers.gitlab_originality_scan: decode payload: %w", err)
	}
	if payload.ReportID == "" {
		return fmt.Errorf("handlers.gitlab_originality_scan: missing report_id")
	}
	if err := h.svc.RunOriginalityScan(ctx, payload.ReportID); err != nil {
		return fmt.Errorf("handlers.gitlab_originality_scan: %w", err)
	}
	return nil
}
