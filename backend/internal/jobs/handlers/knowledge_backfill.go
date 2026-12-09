package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
)

const (
	KnowledgeBackfillIdemKey = "knowledge.backfill.v1"

	knowledgeBackfillBatch = 1000
)

type KnowledgeBackfillHandler struct {
	pool *pgxpool.Pool
	svc  *knowledge.Service
}

func NewKnowledgeBackfillHandler(pool *pgxpool.Pool) *KnowledgeBackfillHandler {
	return &KnowledgeBackfillHandler{pool: pool, svc: knowledge.NewService(pool)}
}

type backfillRow struct {
	id, userID, orgID, corrected string
	mistake                      knowledge.Mistake
	createdAt                    time.Time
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

func (h *KnowledgeBackfillHandler) nextBatch(ctx context.Context, cursor string) ([]backfillRow, error) {
	rows, err := h.pool.Query(ctx, `
		SELECT id::text, user_id::text, COALESCE(org_id::text, ''),
		       COALESCE(meta->>'category', ''), COALESCE(meta->>'sub_topic', ''),
		       COALESCE(meta->>'topic_tag', ''), COALESCE(meta->>'subject', ''),
		       text, COALESCE(meta->>'corrected_text', ''), created_at
		FROM learning_annotations la
		WHERE annotation_type = 'mistake' AND ($1::uuid IS NULL OR id > $1::uuid)
		  AND NOT EXISTS (SELECT 1 FROM concept_attempts a WHERE a.user_id = la.user_id AND a.idem_key = $3 || la.id::text)
		ORDER BY id
		LIMIT $2`, nullIfEmpty(cursor), knowledgeBackfillBatch, knowledge.IdemMistake)
	if err != nil {
		return nil, fmt.Errorf("handlers.knowledge_backfill: query: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (backfillRow, error) {
		var b backfillRow
		err := r.Scan(&b.id, &b.userID, &b.orgID, &b.mistake.Category, &b.mistake.SubTopic, &b.mistake.TopicTag, &b.mistake.Subject, &b.mistake.Text, &b.corrected, &b.createdAt)
		return b, err
	})
	if err != nil {
		return nil, fmt.Errorf("handlers.knowledge_backfill: scan: %w", err)
	}
	return out, nil
}

func (h *KnowledgeBackfillHandler) record(ctx context.Context, b backfillRow) error {
	concept, subject, label, err := h.svc.PlaceMistake(ctx, b.userID, b.mistake)
	if err != nil {
		return fmt.Errorf("handlers.knowledge_backfill: %w", err)
	}
	if label == "" {
		return nil
	}
	_, err = h.svc.Record(ctx, knowledge.RecordInput{
		UserID:     b.userID,
		OrgID:      b.orgID,
		Concept:    concept,
		Cluster:    subject,
		Point:      label,
		Outcome:    knowledge.OutcomeMiss,
		Source:     knowledge.SourceBackfill,
		IdemKey:    knowledge.IdemMistake + b.id,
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
