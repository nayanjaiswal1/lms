package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/jobs"
)

const HandlerAssessmentExpire = "assessment.expire_attempts"

const assessmentExpireBatchLimit = 25

type AssessmentExpireHandler struct {
	handler *assessment.Handler
}

func NewAssessmentExpireHandler(handler *assessment.Handler) *AssessmentExpireHandler {
	return &AssessmentExpireHandler{handler: handler}
}

func (h *AssessmentExpireHandler) Handle(ctx context.Context, job jobs.Job) error {
	count, err := h.handler.AutoSubmitExpiredAttempts(ctx, assessmentExpireBatchLimit)
	if err != nil {
		return fmt.Errorf("assessment.expire_attempts: %w", err)
	}
	slog.Info("assessment.expire_attempts: force-submitted attempts", "count", count)
	return nil
}
