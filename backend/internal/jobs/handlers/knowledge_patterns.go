package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
)

// KnowledgePatternsHandler rewrites each learner's weekly patterns snapshot
// (recurring error signatures, concepts missed in several sessions, idle
// subjects) with plain SQL. It overwrites a row per user, so a rerun is safe.
type KnowledgePatternsHandler struct {
	svc *knowledge.Service
}

func NewKnowledgePatternsHandler(pool *pgxpool.Pool) *KnowledgePatternsHandler {
	return &KnowledgePatternsHandler{svc: knowledge.NewService(pool)}
}

func (h *KnowledgePatternsHandler) Handle(ctx context.Context, _ jobs.Job) error {
	now := time.Now()
	users, err := h.svc.PatternUsers(ctx, now)
	if err != nil {
		return fmt.Errorf("handlers.knowledge_patterns: %w", err)
	}
	for _, userID := range users {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("handlers.knowledge_patterns: %w", err)
		}
		if err := h.svc.RefreshPatterns(ctx, userID, now); err != nil {
			return fmt.Errorf("handlers.knowledge_patterns: user %s: %w", userID, err)
		}
	}
	slog.InfoContext(ctx, "knowledge patterns refreshed", "users", len(users))
	return nil
}
