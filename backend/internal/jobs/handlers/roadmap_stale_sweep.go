package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/paths"
)

// roadmapStaleAfter is how long a roadmap may sit in "generating" before the sweep gives up on it. It is
// well past the generation job's own timeout, so only a lost job or crashed worker can reach it.
const roadmapStaleAfter = 15 * time.Minute

const roadmapStaleReason = "Generation did not finish. Please try regenerating."

// RoadmapStaleSweepHandler is the backstop for roadmaps whose generation job vanished without firing the
// dead-letter hook (e.g. the row was purged or the worker was killed mid-run).
type RoadmapStaleSweepHandler struct {
	repo *paths.Repo
}

// NewRoadmapStaleSweepHandler constructs a RoadmapStaleSweepHandler.
func NewRoadmapStaleSweepHandler(pool *pgxpool.Pool) *RoadmapStaleSweepHandler {
	return &RoadmapStaleSweepHandler{repo: paths.NewRepo(pool)}
}

// Handle fails every roadmap stuck in generating past roadmapStaleAfter.
func (h *RoadmapStaleSweepHandler) Handle(ctx context.Context, _ jobs.Job) error {
	n, err := h.repo.FailStaleGenerating(ctx, time.Now().Add(-roadmapStaleAfter), roadmapStaleReason)
	if err != nil {
		return fmt.Errorf("roadmap.stale_sweep: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "roadmap.stale_sweep: failed stuck roadmaps", "count", n)
	}
	return nil
}
