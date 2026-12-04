package revisionplan

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
)

var ErrCourseNotComplete = errors.New("revisionplan: course not yet completed")

type Service struct {
	repo         *Repo
	pool         *pgxpool.Pool
	jobsRegistry *jobs.Registry
}

func NewService(repo *Repo, pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Service {
	return &Service{repo: repo, pool: pool, jobsRegistry: jobsRegistry}
}

func (s *Service) Generate(ctx context.Context, userID, courseID, orgID string) (RevisionPlan, error) {
	complete, err := s.repo.IsCourseComplete(ctx, userID, courseID)
	if err != nil {
		return RevisionPlan{}, err
	}
	if !complete {
		return RevisionPlan{}, ErrCourseNotComplete
	}

	plan, err := s.repo.CreateOrResetShell(ctx, userID, courseID, orgID)
	if err != nil {
		return RevisionPlan{}, err
	}

	payload := map[string]any{
		"task":      "revision_plan_generate",
		"entity_id": plan.ID,
		"params":    map[string]any{},
	}
	if _, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler:   jobs.HandlerLLM,
		Priority:  jobs.PriorityNormal,
		Payload:   payload,
		OrgID:     &orgID,
		CreatedBy: &userID,
	}); err != nil {
		return RevisionPlan{}, fmt.Errorf("revisionplan: enqueue generation: %w", err)
	}
	return plan, nil
}

func (s *Service) Get(ctx context.Context, userID, courseID string) (RevisionPlan, error) {
	return s.repo.GetForUser(ctx, userID, courseID)
}
