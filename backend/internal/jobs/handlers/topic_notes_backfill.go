package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/wiki"
)

const (
	TopicNotesBackfillIdemKey = "topics.notes_backfill.v1"

	topicNotesBatch = 500
)

type TopicNotesBackfillHandler struct {
	pool *pgxpool.Pool
}

func NewTopicNotesBackfillHandler(pool *pgxpool.Pool) *TopicNotesBackfillHandler {
	return &TopicNotesBackfillHandler{pool: pool}
}

type topicNote struct {
	userID, key, pathID string
	notes               json.RawMessage
}

func (h *TopicNotesBackfillHandler) Handle(ctx context.Context, _ jobs.Job) error {
	lastUser, lastKey, moved := "", "", 0
	for {
		batch, err := h.nextBatch(ctx, lastUser, lastKey)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			slog.InfoContext(ctx, "topic notes backfill done", "moved", moved)
			return nil
		}
		for _, n := range batch {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("handlers.topic_notes_backfill: %w", err)
			}
			md, err := wiki.TipTapToMarkdown(n.notes)
			if err != nil {
				slog.WarnContext(ctx, "topic notes backfill skipped a note", "user", n.userID, "topic", n.key, "err", err)
				continue
			}
			if err := topics.AddNoteIfAbsent(ctx, h.pool, n.userID, n.key, n.pathID, md); err != nil {
				return fmt.Errorf("handlers.topic_notes_backfill: %w", err)
			}
			moved++
		}
		last := batch[len(batch)-1]
		lastUser, lastKey = last.userID, last.key
	}
}

func (h *TopicNotesBackfillHandler) nextBatch(ctx context.Context, lastUser, lastKey string) ([]topicNote, error) {
	rows, err := h.pool.Query(ctx, `
		SELECT t.user_id::text, t.topic_key, t.notes,
		       COALESCE((SELECT pi.path_id::text FROM path_items pi JOIN user_paths up ON up.path_id = pi.path_id AND up.user_id = t.user_id
		                  WHERE pi.topic_key = t.topic_key ORDER BY up.added_at LIMIT 1), '')
		  FROM user_topics t
		 WHERE CASE WHEN jsonb_typeof(t.notes->'content') = 'array' THEN jsonb_array_length(t.notes->'content') > 0 ELSE false END
		   AND ($1 = '' OR (t.user_id, t.topic_key) > ($1::uuid, $2))
		   AND NOT EXISTS (SELECT 1 FROM concept_sections s
		                    WHERE s.user_id = t.user_id AND s.concept_key = t.topic_key AND s.fingerprint = $4)
		 ORDER BY t.user_id, t.topic_key
		 LIMIT $3`, lastUser, lastKey, topicNotesBatch, topics.PathNoteFP)
	if err != nil {
		return nil, fmt.Errorf("handlers.topic_notes_backfill: query: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (topicNote, error) {
		var n topicNote
		err := r.Scan(&n.userID, &n.key, &n.notes, &n.pathID)
		return n, err
	})
	if err != nil {
		return nil, fmt.Errorf("handlers.topic_notes_backfill: scan: %w", err)
	}
	return out, nil
}
