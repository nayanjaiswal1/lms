package handlers

import (
	"context"
	"fmt"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labs"
)

const HandlerLabShareSweep = "lab.share_sweep"

type LabShareSweepHandler struct {
	share *labs.ShareService
}

func NewLabShareSweepHandler(share *labs.ShareService) *LabShareSweepHandler {
	return &LabShareSweepHandler{share: share}
}

func (h *LabShareSweepHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.share.Sweep(ctx); err != nil {
		return fmt.Errorf("lab.share_sweep: %w", err)
	}
	return nil
}
