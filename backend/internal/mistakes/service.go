package mistakes

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/srs"
)

type Service struct {
	repo         *Repo
	pool         *pgxpool.Pool
	jobsRegistry *jobs.Registry
	know         *knowledge.Service
}

func NewService(repo *Repo, pool *pgxpool.Pool, jobsRegistry *jobs.Registry, know *knowledge.Service) *Service {
	return &Service{repo: repo, pool: pool, jobsRegistry: jobsRegistry, know: know}
}

func (s *Service) LogMistake(ctx context.Context, userID string, req LogRequest) (Entry, error) {
	entries, err := s.LogMistakes(ctx, userID, []LogRequest{req})
	if err != nil {
		return Entry{}, err
	}
	return entries[0], nil
}

const MaxBatch = 20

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
		if !knowledge.ValidErrType(reqs[i].ErrType) {
			return nil, fmt.Errorf("mistakes: unknown err_type %q", reqs[i].ErrType)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mistakes.LogMistakes: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	existing, err := s.repo.Categories(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	for i := range reqs {
		reqs[i].Category = SnapCategory(reqs[i].Category, existing)
		existing = append(existing, CategoryCount{Label: reqs[i].Category})
	}

	entries, err := s.repo.CreateManyTx(ctx, tx, userID, reqs)
	if err != nil {
		return nil, fmt.Errorf("mistakes.LogMistakes: %w", err)
	}
	cards := make([]srs.CreateCardRequest, len(entries))
	for i := range entries {
		cards[i] = srs.CreateCardRequest{
			AnnotationID: &entries[i].ID,
			Front:        entries[i].OriginalText + " — what's the correction?",
			Back:         entries[i].CorrectedText,
			SourceType:   "mistake",
		}
	}
	if _, err := srs.CreateCardsTx(ctx, tx, userID, cards); err != nil {
		return nil, fmt.Errorf("mistakes: create revision cards: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("mistakes.LogMistakes: commit: %w", err)
	}

	s.noteMistakes(ctx, userID, reqs, entries)
	for _, e := range entries {
		if err := jobs.EnqueueAnnotationCard(ctx, s.pool, s.jobsRegistry, userID, e.ID); err != nil {
			slog.WarnContext(ctx, "mistakes: queue card polish", "annotation_id", e.ID, "error", err)
		}
	}
	return entries, nil
}

func (s *Service) noteMistakes(ctx context.Context, userID string, reqs []LogRequest, entries []Entry) {
	for i, e := range entries {
		m := knowledge.Mistake{Category: e.Category, SubTopic: e.SubTopic, Text: e.OriginalText}
		if e.TopicTag != nil {
			m.TopicTag = *e.TopicTag
		}
		if e.Subject != nil {
			m.Subject = *e.Subject
		}
		concept, subject, label, err := s.know.PlaceMistake(ctx, userID, m)
		if err != nil {
			slog.WarnContext(ctx, "knowledge: placement failed", "annotation", e.ID, "err", err)
			continue
		}
		if label == "" {
			continue
		}
		s.know.Note(ctx, knowledge.RecordInput{
			UserID: userID, Concept: concept, Cluster: subject, Point: label, Outcome: knowledge.OutcomeMiss,
			Source: knowledge.SourceMistake, IdemKey: knowledge.IdemMistake + e.ID,
			ErrType: reqs[i].ErrType, ErrSig: knowledge.MistakeSig(e.Category, e.SubTopic),
		})
	}
}
