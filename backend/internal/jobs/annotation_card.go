package jobs

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	TaskAnnotationCardGenerate = "annotation_card_generate"

	TaskMistakeCardGenerateLegacy = "mistake_card_generate"
)

func EnqueueAnnotationCard(ctx context.Context, pool *pgxpool.Pool, registry *Registry, userID, annotationID string) error {
	if _, err := Enqueue(ctx, pool, registry, EnqueueParams{
		Handler:   HandlerLLM,
		Priority:  PriorityNormal,
		CreatedBy: &userID,
		Payload: map[string]any{
			"task":      TaskAnnotationCardGenerate,
			"entity_id": annotationID,
			"params":    map[string]any{},
		},
	}); err != nil {
		return fmt.Errorf("jobs: enqueue annotation card: %w", err)
	}
	return nil
}
