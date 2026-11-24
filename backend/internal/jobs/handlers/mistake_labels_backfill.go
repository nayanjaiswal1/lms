package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/mistakes"
)

// MistakeLabelsBackfillIdemKey makes the one-time enqueue at startup a no-op once it has run.
const MistakeLabelsBackfillIdemKey = "mistakes.labels.v1"

// MistakeLabelsBackfillHandler merges each user's near-duplicate mistake
// categories (Grammar / grammar / English grammar) into the most used one. A
// rerun finds nothing left to merge, so it is idempotent.
type MistakeLabelsBackfillHandler struct {
	pool *pgxpool.Pool
	repo *mistakes.Repo
}

func NewMistakeLabelsBackfillHandler(pool *pgxpool.Pool) *MistakeLabelsBackfillHandler {
	return &MistakeLabelsBackfillHandler{pool: pool, repo: mistakes.NewRepo(pool)}
}

func (h *MistakeLabelsBackfillHandler) Handle(ctx context.Context, _ jobs.Job) error {
	users, err := h.users(ctx)
	if err != nil {
		return err
	}
	merged := 0
	for _, userID := range users {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("handlers.mistake_labels_backfill: %w", err)
		}
		n, err := h.mergeUser(ctx, userID)
		if err != nil {
			return err
		}
		merged += n
	}
	slog.InfoContext(ctx, "mistake labels backfill done", "users", len(users), "relabelled", merged)
	return nil
}

func (h *MistakeLabelsBackfillHandler) users(ctx context.Context) ([]string, error) {
	rows, err := h.pool.Query(ctx, `SELECT DISTINCT user_id::text FROM learning_annotations WHERE annotation_type = 'mistake'`)
	if err != nil {
		return nil, fmt.Errorf("handlers.mistake_labels_backfill: users: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("handlers.mistake_labels_backfill: users: %w", err)
	}
	return out, nil
}

// mergeUser relabels one user's mistakes in one transaction (labels are read in
// the same snapshot) and returns the rows changed. The first merge keeps the
// original label in meta.category_original, so the merge can be undone.
func (h *MistakeLabelsBackfillHandler) mergeUser(ctx context.Context, userID string) (int, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("handlers.mistake_labels_backfill: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	labels, err := h.repo.Categories(ctx, tx, userID)
	if err != nil {
		return 0, err
	}
	canon := mistakes.CanonicalMap(labels)
	if len(canon) == 0 {
		return 0, nil
	}
	n := 0
	for from, to := range canon {
		tag, err := tx.Exec(ctx,
			`UPDATE learning_annotations
			    SET meta = jsonb_set(CASE WHEN meta ? 'category_original' THEN meta
			                              ELSE jsonb_set(meta, '{category_original}', to_jsonb($2::text)) END,
			                         '{category}', to_jsonb($3::text))
			  WHERE user_id = $1 AND annotation_type = 'mistake' AND meta->>'category' = $2`, userID, from, to)
		if err != nil {
			return 0, fmt.Errorf("handlers.mistake_labels_backfill: relabel %q: %w", from, err)
		}
		n += int(tag.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("handlers.mistake_labels_backfill: commit: %w", err)
	}
	return n, nil
}
