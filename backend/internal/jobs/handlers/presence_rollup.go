package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/presence"
)

// PresenceRollupHandler is the hourly job behind the public pages' community stats (internal/presence).
type PresenceRollupHandler struct{ svc *presence.Service }

func NewPresenceRollupHandler(svc *presence.Service) *PresenceRollupHandler {
	return &PresenceRollupHandler{svc: svc}
}

func (h *PresenceRollupHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.Rollup(ctx, time.Now()); err != nil {
		return fmt.Errorf("handlers.presence_rollup: %w", err)
	}
	return nil
}
