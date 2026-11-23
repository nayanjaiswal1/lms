package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
)

const (
	// KnowledgeBackfillIdemKey makes the one-time enqueue at startup a no-op once it has run.
	KnowledgeBackfillIdemKey = "knowledge.backfill.v1"

	knowledgeBackfillBatch      = 1000
	knowledgeBackfillGeneral    = "mistakes"
	knowledgeBackfillKeyRunes   = 80
	knowledgeBackfillLabelRunes = 200
	knowledgeBackfillIdemPrefix = "bf:"
)

// KnowledgeBackfillHandler replays the existing mistake log into the knowledge
// ledger as misses. Every attempt carries the idempotency key "bf:<annotation id>",
// so a retry, a crash or a second run adds nothing.
type KnowledgeBackfillHandler struct {
	pool *pgxpool.Pool
	svc  *knowledge.Service
}

func NewKnowledgeBackfillHandler(pool *pgxpool.Pool) *KnowledgeBackfillHandler {
	return &KnowledgeBackfillHandler{pool: pool, svc: knowledge.NewService(pool)}
}

type backfillRow struct {
	id, userID, orgID, category, subTopic, concept, text, corrected string
	createdAt                                                       time.Time
}

func (h *KnowledgeBackfillHandler) Handle(ctx context.Context, _ jobs.Job) error {
	cursor, recorded := "", 0
	for {
		batch, err := h.nextBatch(ctx, cursor)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			slog.InfoContext(ctx, "knowledge backfill done", "recorded", recorded)
			return nil
		}
		for _, row := range batch {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("handlers.knowledge_backfill: %w", err)
			}
			if err := h.record(ctx, row); err != nil {
				return err
			}
			recorded++
		}
		cursor = batch[len(batch)-1].id
	}
}

// nextBatch reads the next page of mistake annotations after cursor (keyset on id).
func (h *KnowledgeBackfillHandler) nextBatch(ctx context.Context, cursor string) ([]backfillRow, error) {
	rows, err := h.pool.Query(ctx, `
		SELECT id::text, user_id::text, COALESCE(org_id::text, ''),
		       COALESCE(meta->>'category', ''), COALESCE(meta->>'sub_topic', ''),
		       COALESCE(NULLIF(meta->>'topic_tag', ''), NULLIF(meta->>'subject', ''), $3),
		       text, COALESCE(meta->>'corrected_text', ''), created_at
		FROM learning_annotations
		WHERE annotation_type = 'mistake' AND ($1::uuid IS NULL OR id > $1::uuid)
		ORDER BY id
		LIMIT $2`, nullIfEmpty(cursor), knowledgeBackfillBatch, knowledgeBackfillGeneral)
	if err != nil {
		return nil, fmt.Errorf("handlers.knowledge_backfill: query: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (backfillRow, error) {
		var b backfillRow
		err := r.Scan(&b.id, &b.userID, &b.orgID, &b.category, &b.subTopic, &b.concept, &b.text, &b.corrected, &b.createdAt)
		return b, err
	})
	if err != nil {
		return nil, fmt.Errorf("handlers.knowledge_backfill: scan: %w", err)
	}
	return out, nil
}

func (h *KnowledgeBackfillHandler) record(ctx context.Context, b backfillRow) error {
	label := strings.TrimSpace(b.category)
	if label == "" {
		label = strings.TrimSpace(b.text)
	} else if st := strings.TrimSpace(b.subTopic); st != "" {
		label += ": " + st
	}
	if label == "" {
		return nil // nothing to name the point after
	}
	_, err := h.svc.Record(ctx, knowledge.RecordInput{
		UserID:     b.userID,
		OrgID:      b.orgID,
		Concept:    knowledge.TruncateRunes(strings.TrimSpace(b.concept), knowledgeBackfillKeyRunes),
		Point:      knowledge.TruncateRunes(label, knowledgeBackfillLabelRunes),
		Outcome:    knowledge.OutcomeMiss,
		Source:     knowledge.SourceBackfill,
		IdemKey:    knowledgeBackfillIdemPrefix + b.id,
		ErrSig:     b.corrected,
		OccurredAt: b.createdAt,
	})
	if err != nil && !errors.Is(err, knowledge.ErrInvalid) {
		return fmt.Errorf("handlers.knowledge_backfill: record %s: %w", b.id, err)
	}
	if err != nil {
		slog.WarnContext(ctx, "knowledge backfill skipped annotation", "annotation", b.id, "err", err)
	}
	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
