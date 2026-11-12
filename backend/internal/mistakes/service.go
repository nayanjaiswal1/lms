package mistakes

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/srs"
)

// Service is the one place mistake-logging spans two packages: writing the
// event, and auto-creating the SRS revision card for it. Every other
// operation (list, summary, delete) is a single repo call and goes straight
// through the handler/MCP tool with no service wrapper.
type Service struct {
	repo         *Repo
	pool         *pgxpool.Pool
	jobsRegistry *jobs.Registry
}

func NewService(repo *Repo, pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Service {
	return &Service{repo: repo, pool: pool, jobsRegistry: jobsRegistry}
}

// LogMistake records the mistake and creates its spaced-revision card in one
// transaction, so a mistake never exists without its card. Each mistake gets
// its own card, linked by annotation_id. The card starts with a naive
// templated front/back so it is servable right away; an async
// annotation_card_generate job (internal/jobs/handlers/llm.go) then rewrites
// it into an AI-authored card.
func (s *Service) LogMistake(ctx context.Context, userID string, req LogRequest) (Entry, error) {
	entries, err := s.LogMistakes(ctx, userID, []LogRequest{req})
	if err != nil {
		return Entry{}, err
	}
	return entries[0], nil
}

// MaxBatch bounds one LogMistakes call.
const MaxBatch = 20

// LogMistakes records every mistake and its card in ONE transaction: all are
// logged or none. Inputs are validated before the transaction opens.
func (s *Service) LogMistakes(ctx context.Context, userID string, reqs []LogRequest) ([]Entry, error) {
	if len(reqs) == 0 || len(reqs) > MaxBatch {
		return nil, fmt.Errorf("mistakes: log between 1 and %d mistakes per call", MaxBatch)
	}
	for i := range reqs {
		category, err := NormalizeCategory(reqs[i].Category)
		if err != nil {
			return nil, err
		}
		reqs[i].Category = category
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mistakes.LogMistakes: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	entries := make([]Entry, 0, len(reqs))
	for _, req := range reqs {
		entry, err := s.repo.CreateTx(ctx, tx, userID, req)
		if err != nil {
			return nil, fmt.Errorf("mistakes.LogMistakes: %w", err)
		}
		if _, err := srs.CreateCardTx(ctx, tx, userID, srs.CreateCardRequest{
			AnnotationID: &entry.ID,
			Front:        entry.OriginalText + " — what's the correction?",
			Back:         entry.CorrectedText,
			SourceType:   "mistake",
		}); err != nil {
			return nil, fmt.Errorf("mistakes: create revision card: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("mistakes.LogMistakes: commit: %w", err)
	}

	for _, e := range entries {
		if err := jobs.EnqueueAnnotationCard(ctx, s.pool, s.jobsRegistry, userID, e.ID); err != nil {
			return nil, fmt.Errorf("mistakes: %w", err)
		}
	}
	return entries, nil
}
