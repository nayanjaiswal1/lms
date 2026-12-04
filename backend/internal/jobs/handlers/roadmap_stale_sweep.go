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

const roadmapStaleAfter = 15 * time.Minute

const roadmapStaleReason = "Generation did not finish. Please try regenerating."

type RoadmapStaleSweepHandler struct {
	repo *paths.Repo
}

func NewRoadmapStaleSweepHandler(pool *pgxpool.Pool) *RoadmapStaleSweepHandler {
	return &RoadmapStaleSweepHandler{repo: paths.NewRepo(pool)}
}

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
