package paths

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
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
	ErrGenerationBusy  = errors.New("paths: another generation is starting")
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

// generationJobTimeoutMS bounds one generation job: the AI call (LLM_TIMEOUT) plus catalog matching and the
// tree write, which the default 30s job timeout cannot fit.
const generationJobTimeoutMS = 150_000

// generationMaxRetries is 0: a failed attempt has already paid for an AI call and marked the roadmap
// failed, so the user retries via Regenerate (which counts against the daily limit) instead.
const generationMaxRetries = 0

func (s *Service) enqueueGeneration(ctx context.Context, pathID, userID string, orgID *string) error {
	timeoutMS, maxRetries := generationJobTimeoutMS, generationMaxRetries
	_, err := jobs.Enqueue(ctx, s.pool, s.jobsRegistry, jobs.EnqueueParams{
		Handler: jobs.HandlerLLM,
		Payload: map[string]any{
			"task":      generateTask,
			"entity_id": pathID,
			"params":    map[string]any{},
		},
		Priority:   jobs.PriorityNormal,
		OrgID:      orgID,
		CreatedBy:  &userID,
		TimeoutMS:  &timeoutMS,
		MaxRetries: &maxRetries,
	})
	if err != nil {
		return fmt.Errorf("paths: enqueue generation: %w", err)
	}
	return nil
}

// startGeneration is the one path into a generation. In a single transaction, under a per-user advisory
// lock, it checks the daily cap and runs prepare (which inserts or flips the roadmap to generating and
// returns its id and org); it commits, and only then enqueues the job, so no pooled connection is held
// across the queue's own pool calls. The lock is try-only (a waiting request would pin a connection the
// holder may need). A roadmap that is generating without a job yet counts toward the cap (see
// CountRecentGenerations), which keeps the cap sound across the commit-then-enqueue window.
func (s *Service) startGeneration(ctx context.Context, userID string, prepare func(pgx.Tx) (pathID string, orgID *string, err error)) error {
	pathID, orgID, err := s.reserveGeneration(ctx, userID, prepare)
	if err != nil {
		return err
	}
	if err := s.enqueueGeneration(ctx, pathID, userID, orgID); err != nil {
		// don't leave the shell spinning forever
		if markErr := s.repo.MarkFailed(ctx, pathID, "Could not start generation. Please try regenerating."); markErr != nil {
			return fmt.Errorf("%w (and mark failed: %v)", err, markErr)
		}
		return err
	}
	return nil
}

func (s *Service) reserveGeneration(ctx context.Context, userID string, prepare func(pgx.Tx) (string, *string, error)) (string, *string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("paths: generation quota: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var locked bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))`, generateTask+":"+userID).Scan(&locked); err != nil {
		return "", nil, fmt.Errorf("paths: generation quota: lock: %w", err)
	}
	if !locked {
		return "", nil, ErrGenerationBusy
	}
	n, err := CountRecentGenerations(ctx, tx, userID)
	if err != nil {
		return "", nil, err
	}
	if n >= maxGenerationsPerDay {
		return "", nil, ErrGenerationLimit
	}
	pathID, orgID, err := prepare(tx)
	if err != nil {
		return "", nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", nil, fmt.Errorf("paths: generation quota: commit: %w", err)
	}
	return pathID, orgID, nil
}

// Generate validates the goal, inserts a roadmap shell (status generating) and enqueues async generation.
func (s *Service) Generate(ctx context.Context, userID string, orgID *string, req GenerateRequest) (Path, error) {
	goal := strings.TrimSpace(req.GoalDescription)
	if goal == "" {
		return Path{}, ErrInvalidGoal
	}
	goal = truncate(goal, 2000)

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
	var created Path
	if err := s.startGeneration(ctx, userID, func(tx pgx.Tx) (string, *string, error) {
		var err error
		created, err = createRoadmapTx(ctx, tx, nr, nil)
		return created.ID, orgID, err
	}); err != nil {
		return Path{}, err
	}
	return created, nil
}

// Regenerate re-runs generation into the same roadmap, replacing its tree once the job finishes.
// ErrAlreadyGenerating if a generation is in flight; ErrNotFound unless userID owns the roadmap.
// The job is scoped to the roadmap's own org, which the handler checks against the roadmap.
func (s *Service) Regenerate(ctx context.Context, id, userID string) (Path, error) {
	if err := s.startGeneration(ctx, userID, func(tx pgx.Tx) (string, *string, error) {
		orgID, err := setGenerating(ctx, tx, id, userID)
		return id, orgID, err
	}); err != nil {
		return Path{}, err
	}
	return s.repo.GetPath(ctx, id, userID)
}

// Fork copies a list userID can view into a new list they own (ForkList), or else a public roadmap into
// a brand-new roadmap owned by userID, active immediately (no AI
// call — the content already exists). Resource links are re-matched against the caller's own org scope
// rather than copied verbatim (see RematchForOrg) so a fork never points at content the new owner's
// org can't see; progress is never copied (every item gets its own rm:<id> topic_tag).
func (s *Service) Fork(ctx context.Context, sourceID, userID string, orgID *string) (Path, bool, error) {
	if list, created, err := s.repo.ForkList(ctx, sourceID, userID); !errors.Is(err, ErrNotFound) {
		return list, created, err
	}
	src, items, err := s.repo.loadPublicRoadmap(ctx, sourceID)
	if err != nil {
		return Path{}, false, err
	}
	tree, err := RematchForOrg(ctx, s.pool, orgID, roadmapTree{Items: items, GroupMeta: src.GroupMeta})
	if err != nil {
		return Path{}, false, err
	}
	p, err := s.repo.CreateRoadmap(ctx, newRoadmap{
		UserID: userID, OrgID: orgID, Name: src.Name, Slug: Slugify(src.Name), Description: src.Description,
		Goal: *src.GoalDescription, TargetRole: src.TargetRole, SkillLevel: src.SkillLevel,
		TimeframeWeeks: src.TimeframeWeeks, FocusAreas: src.FocusAreas,
		Mode: ModeDefined, Status: StatusActive, SourcePathID: &src.ID,
	}, &tree)
	return p, err == nil, err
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
