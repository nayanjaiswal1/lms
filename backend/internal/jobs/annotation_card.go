package jobs

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// TaskAnnotationCardGenerate is the llm.task name that rewrites the
	// templated SRS card of a mistake or highlight annotation into an
	// AI-authored one.
	TaskAnnotationCardGenerate = "annotation_card_generate"
	// TaskMistakeCardGenerateLegacy is the pre-generalisation name of the same
	// task; the worker still accepts it so jobs queued before the rename drain.
	TaskMistakeCardGenerateLegacy = "mistake_card_generate"
)

// EnqueueAnnotationCard queues the one AI call that polishes the card linked to
// annotationID. Callers commit the annotation and its templated card first, so
// a failed or skipped AI call leaves a working card behind.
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
