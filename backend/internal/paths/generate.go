package paths

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/jobs"
)

// maxGenerationsPerDay caps how many roadmap generations (create or regenerate)
// a user can trigger per day — same cost class and pattern as
// interviewprep.maxPlansPerDay (each generation is one AI call).
const maxGenerationsPerDay = 3

// generateTask is the payload "task" of the shared LLM job handler (jobs/handlers/llm.go).
const generateTask = "roadmap_generate"

var (
	ErrInvalidGoal     = errors.New("paths: goal_description is required")
	ErrGenerationLimit = errors.New("paths: daily roadmap generation limit reached")
)

// Service holds the roadmap flows that span the repo and the job queue: AI generation (async), regenerate
// and fork. Generation runs through the shared job queue (handlers.HandlerLLM, task "roadmap_generate")
// so a large phases -> milestones -> modules generation never holds an HTTP request open.
type Service struct {
	repo         *Repo
	pool         *pgxpool.Pool
	jobsRegistry *jobs.Registry
}

func NewService(repo *Repo, pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Service {
	return &Service{repo: repo, pool: pool, jobsRegistry: jobsRegistry}
}

func (s *Service) enqueueGeneration(ctx context.Context, pathID, userID string, orgID *string) error {
	_, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: jobs.HandlerLLM,
		Payload: map[string]any{
			"task":      generateTask,
			"entity_id": pathID,
			"params":    map[string]any{},
		},
		Priority:  jobs.PriorityNormal,
		OrgID:     orgID,
		CreatedBy: &userID,
	})
	if err != nil {
		return fmt.Errorf("paths: enqueue generation: %w", err)
	}
	return nil
}

// checkGenerationQuota enforces the daily cap shared by Generate and Regenerate.
func (s *Service) checkGenerationQuota(ctx context.Context, userID string) error {
	n, err := s.repo.CountRecentGenerations(ctx, userID)
	if err != nil {
		return err
	}
	if n >= maxGenerationsPerDay {
		return ErrGenerationLimit
	}
	return nil
}

// Generate validates the goal, inserts a roadmap shell (status generating) and enqueues async generation.
func (s *Service) Generate(ctx context.Context, userID string, orgID *string, req GenerateRequest) (Path, error) {
	goal := strings.TrimSpace(req.GoalDescription)
	if goal == "" {
		return Path{}, ErrInvalidGoal
	}
	goal = truncate(goal, 2000)
	if err := s.checkGenerationQuota(ctx, userID); err != nil {
		return Path{}, err
	}

	title := truncate(strings.TrimSpace(req.Title), 200)
	if title == "" {
		title = defaultTitle(req.TargetRole, goal)
	}
	nr := newRoadmap{
		UserID: userID, OrgID: orgID, Name: title, Slug: Slugify(title), Goal: goal,
		TargetRole: optText(req.TargetRole), SkillLevel: optText(req.SkillLevel), FocusAreas: req.FocusAreas,
		Mode: ModeGenerated, Status: StatusGenerating,
	}
	if req.TimeframeWeeks > 0 {
		weeks := min(req.TimeframeWeeks, MaxTimeframeWeeks)
		nr.TimeframeWeeks = &weeks
	}
	created, err := s.repo.CreateRoadmap(ctx, nr, nil)
	if err != nil {
		return Path{}, err
	}
	if err := s.enqueueGeneration(ctx, created.ID, userID, orgID); err != nil {
		// don't leave the shell spinning forever
		if markErr := s.repo.MarkFailed(ctx, created.ID, "Could not start generation. Please try regenerating."); markErr != nil {
			return Path{}, fmt.Errorf("%w (and mark failed: %v)", err, markErr)
		}
		return Path{}, err
	}
	return created, nil
}

// Regenerate re-runs generation into the same roadmap, replacing its tree once the job finishes.
// ErrAlreadyGenerating if a generation is in flight; ErrNotFound unless userID owns the roadmap.
func (s *Service) Regenerate(ctx context.Context, id, userID string, orgID *string) (Path, error) {
	if err := s.checkGenerationQuota(ctx, userID); err != nil {
		return Path{}, err
	}
	if err := s.repo.SetGenerating(ctx, id, userID); err != nil {
		return Path{}, err
	}
	if err := s.enqueueGeneration(ctx, id, userID, orgID); err != nil {
		if markErr := s.repo.MarkFailed(ctx, id, "Could not start generation. Please try regenerating."); markErr != nil {
			return Path{}, fmt.Errorf("%w (and mark failed: %v)", err, markErr)
		}
		return Path{}, err
	}
	return s.repo.GetPath(ctx, id, userID)
}

// Fork copies a public roadmap into a brand-new roadmap owned by userID, active immediately (no AI
// call — the content already exists). Resource links are re-matched against the caller's own org scope
// rather than copied verbatim (see RematchForOrg) so a fork never points at content the new owner's
// org can't see; progress is never copied (every item gets its own rm:<id> topic_tag).
func (s *Service) Fork(ctx context.Context, sourceID, userID string, orgID *string) (Path, error) {
	src, items, err := s.repo.loadPublicRoadmap(ctx, sourceID)
	if err != nil {
		return Path{}, err
	}
	tree, err := RematchForOrg(ctx, s.pool, orgID, roadmapTree{Items: items, GroupMeta: src.GroupMeta})
	if err != nil {
		return Path{}, err
	}
	return s.repo.CreateRoadmap(ctx, newRoadmap{
		UserID: userID, OrgID: orgID, Name: src.Name, Slug: Slugify(src.Name), Description: src.Description,
		Goal: *src.GoalDescription, TargetRole: src.TargetRole, SkillLevel: src.SkillLevel,
		TimeframeWeeks: src.TimeframeWeeks, FocusAreas: src.FocusAreas,
		Mode: ModeDefined, Status: StatusActive, SourcePathID: &src.ID,
	}, &tree)
}

func defaultTitle(targetRole, goal string) string {
	if strings.TrimSpace(targetRole) != "" {
		return "Roadmap: " + strings.TrimSpace(targetRole)
	}
	runes := []rune(goal)
	if len(runes) > 60 {
		// Cap the whole title at 60 runes: 59 of goal plus the ellipsis.
		// (Cutting at 60 and appending "…" yields 61 with zero shortening
		// for a 61-rune goal.) Rune-wise, so a multibyte tail is never split.
		return "Roadmap: " + strings.TrimSpace(string(runes[:59])) + "…"
	}
	return "Roadmap: " + goal
}
