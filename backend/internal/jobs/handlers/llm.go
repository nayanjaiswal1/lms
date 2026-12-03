package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/revisionplan"
)

// annotationCardAIKey is the learning_annotations.meta flag set once the
// annotation's card has been rewritten by the AI.
const annotationCardAIKey = "card_ai"

// roadmapPersistTimeout bounds catalog matching plus the tree write after the AI call returns.
const roadmapPersistTimeout = 60 * time.Second

// failureWriteTimeout bounds the write that records a failed generation.
const failureWriteTimeout = 10 * time.Second

// A throttled provider is retried every llmThrottleDelay (or its Retry-After,
// capped at llmMaxThrottleDelay) without spending retries. llmThrottleRuns
// delays cover at least a day, long enough to outlive a daily quota.
const (
	llmThrottleDelay    = 15 * time.Minute
	llmMaxThrottleDelay = 20 * time.Minute
	llmThrottleRuns     = 96
)

// deferThrottled is only for tasks that leave their row untouched on failure; a
// task that has already marked its row failed must not run again later.
func deferThrottled(err error) error {
	var apiErr *ai.APIError
	if errors.As(err, &apiErr) && apiErr.Throttled() {
		delay := min(max(apiErr.RetryAfter, llmThrottleDelay), llmMaxThrottleDelay)
		return jobs.RetryAfterLimited(err, delay, llmThrottleRuns)
	}
	return err
}

// markGenerationFailed records a failed generation on a context detached from the job's. After an AI
// timeout the job context has usually hit its own deadline, and a MarkFailed on it would fail too and
// leave the row stuck in "generating".
func markGenerationFailed(ctx context.Context, mark func(context.Context, string, string) error, id, reason string) error {
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), failureWriteTimeout)
	defer cancel()
	return mark(wctx, id, reason)
}

// LLMPayload is the JSON payload for llm.task jobs.
type LLMPayload struct {
	Task     string         `json:"task"`      // course_outline | interview_review
	EntityID string         `json:"entity_id"` // course_id or practice_session_id
	Params   map[string]any `json:"params"`
}

// LLMHandler implements jobs.Handler for HandlerLLM jobs.
type LLMHandler struct {
	pool *pgxpool.Pool
	ai   ai.LLMProvider
	cfg  *config.Config
}

// NewLLMHandler constructs an LLMHandler with all dependencies injected.
func NewLLMHandler(pool *pgxpool.Pool, aiProvider ai.LLMProvider, cfg *config.Config) *LLMHandler {
	return &LLMHandler{
		pool: pool,
		ai:   aiProvider,
		cfg:  cfg,
	}
}

// requireOrgScope is the tenant-isolation guard every job in this file must run
// against the row it just loaded. A job scoped to an org only ever processes
// entities belonging to that org; nil/empty job.OrgID means the job is
// platform-wide and is not scoped. A nil (or empty) entity org can never match
// a scoped job, so a future handler that forgets its own nil-check still gets
// the safe answer by calling this instead of hand-rolling the comparison.
func requireOrgScope(job jobs.Job, entityOrgID *string, task, entity string) error {
	if job.OrgID == nil || *job.OrgID == "" {
		return nil
	}
	if entityOrgID == nil || *entityOrgID != *job.OrgID {
		return fmt.Errorf("handlers.llm: %s: org_id mismatch, refusing to process (%s)", task, entity)
	}
	return nil
}

// Handle dispatches an LLM job to the appropriate task handler.
func (h *LLMHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p LLMPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return fmt.Errorf("handlers.llm: unmarshal payload: %w", err)
	}
	if p.Task == "" {
		return fmt.Errorf("handlers.llm: payload missing task")
	}
	if p.EntityID == "" {
		return fmt.Errorf("handlers.llm: payload missing entity_id")
	}

	switch p.Task {
	case "course_outline":
		return deferThrottled(h.handleCourseOutline(ctx, job, p))
	case "interview_review":
		return deferThrottled(h.handleInterviewReview(ctx, job, p))
	case "roadmap_generate":
		return h.handleRoadmapGenerate(ctx, job, p)
	case "revision_plan_generate":
		return h.handleRevisionPlanGenerate(ctx, job, p)
	case jobs.TaskAnnotationCardGenerate, jobs.TaskMistakeCardGenerateLegacy:
		return deferThrottled(h.handleAnnotationCardGenerate(ctx, p))
	default:
		return fmt.Errorf("handlers.llm: unknown LLM task: %s", p.Task)
	}
}

// handleCourseOutline generates and stores an AI course outline for a course that
// has only its default "Introduction" section and no modules yet.
func (h *LLMHandler) handleCourseOutline(ctx context.Context, job jobs.Job, p LLMPayload) error {
	// Fetch the course to verify it exists and retrieve org_id for tenant isolation.
	var courseOrgID, courseTitle, courseDifficulty string
	var courseDescription *string
	err := h.pool.QueryRow(ctx,
		`SELECT org_id, title, difficulty, description FROM courses WHERE id = $1`, p.EntityID,
	).Scan(&courseOrgID, &courseTitle, &courseDifficulty, &courseDescription)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("handlers.llm: course_outline: course %s not found", p.EntityID)
		}
		return fmt.Errorf("handlers.llm: course_outline: fetch course %s: %w", p.EntityID, err)
	}

	// Tenant isolation: if the job is scoped to an org, verify the course belongs to it.
	if err := requireOrgScope(job, &courseOrgID, "course_outline", fmt.Sprintf("course %s", p.EntityID)); err != nil {
		return err
	}

	// Idempotency: skip if the course already has at least one module generated.
	// A freshly created course has exactly one section ("Introduction") and no modules.
	var moduleCount int
	if err := h.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL`, p.EntityID,
	).Scan(&moduleCount); err != nil {
		return fmt.Errorf("handlers.llm: course_outline: count modules %s: %w", p.EntityID, err)
	}
	if moduleCount > 0 {
		slog.InfoContext(ctx, "handlers.llm: course_outline already generated, skipping",
			"course_id", p.EntityID, "module_count", moduleCount)
		return nil
	}

	if !h.ai.Available() {
		return fmt.Errorf("handlers.llm: course_outline: AI provider not available")
	}

	// Resolve generation parameters from job payload overrides or course
	// defaults. The clamps and fallbacks live in ai.OutlineParams.Normalize so
	// this job and the instructor's sync preview cannot disagree.
	level := courseDifficulty
	if v, ok := p.Params["level"].(string); ok && v != "" {
		level = v
	}
	var requestedCount int
	if v, ok := p.Params["module_count"].(float64); ok && v > 0 {
		requestedCount = int(v)
	}

	topic := courseTitle
	if courseDescription != nil && *courseDescription != "" {
		topic = courseTitle + ": " + *courseDescription
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()

	outline, model, err := ai.GenerateOutline(llmCtx, h.ai, ai.OutlineParams{
		Topic:       topic,
		Level:       level,
		ModuleCount: requestedCount,
	})
	if err != nil {
		switch {
		case errors.Is(err, ai.ErrOutlineUnparsable):
			return fmt.Errorf("handlers.llm: course_outline: parse AI response (course %s): %w", p.EntityID, err)
		case errors.Is(err, ai.ErrOutlineTopicRequired):
			return fmt.Errorf("handlers.llm: course_outline: empty topic (course %s)", p.EntityID)
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			return fmt.Errorf("handlers.llm: course_outline: AI timed out (course %s): %w", p.EntityID, err)
		default:
			return fmt.Errorf("handlers.llm: course_outline: AI call (course %s): %w", p.EntityID, err)
		}
	}

	if len(outline.Sections) == 0 {
		return fmt.Errorf("handlers.llm: course_outline: AI returned no sections (course %s)", p.EntityID)
	}

	// Persist the outline inside a transaction.
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("handlers.llm: course_outline: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Remove the auto-created "Introduction" section so we can replace it with the
	// AI-generated structure.
	if _, err := tx.Exec(ctx,
		`DELETE FROM course_sections WHERE course_id = $1`, p.EntityID,
	); err != nil {
		return fmt.Errorf("handlers.llm: course_outline: delete default section (course %s): %w", p.EntityID, err)
	}

	for sectionPos, sec := range outline.Sections {
		var sectionID string
		if err := tx.QueryRow(ctx,
			`INSERT INTO course_sections (course_id, title, position) VALUES ($1, $2, $3) RETURNING id`,
			p.EntityID, sec.Title, sectionPos,
		).Scan(&sectionID); err != nil {
			return fmt.Errorf("handlers.llm: course_outline: insert section %d (course %s): %w", sectionPos, p.EntityID, err)
		}

		for modPos, mod := range sec.Modules {
			modType := mod.Type
			switch modType {
			case "video", "pdf", "notes", "assessment":
			default:
				modType = "notes"
			}
			estimatedMin := mod.EstimatedMinutes
			var estimatedMinPtr *int
			if estimatedMin > 0 {
				estimatedMinPtr = &estimatedMin
			}
			var contentBody *string
			if mod.Description != "" {
				contentBody = &mod.Description
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO course_modules (course_id, section_id, title, type, position, content_body, estimated_minutes)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				p.EntityID, sectionID, mod.Title, modType, modPos, contentBody, estimatedMinPtr,
			); err != nil {
				return fmt.Errorf("handlers.llm: course_outline: insert module %d in section %d (course %s): %w", modPos, sectionPos, p.EntityID, err)
			}
		}
	}

	// Update the course updated_at so the frontend knows generation is complete.
	if _, err := tx.Exec(ctx,
		`UPDATE courses SET updated_at = now() WHERE id = $1`, p.EntityID,
	); err != nil {
		return fmt.Errorf("handlers.llm: course_outline: update course updated_at (course %s): %w", p.EntityID, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("handlers.llm: course_outline: commit tx (course %s): %w", p.EntityID, err)
	}

	slog.InfoContext(ctx, "handlers.llm: course outline generated and stored",
		"course_id", p.EntityID,
		"sections", len(outline.Sections),
		"model", model)
	return nil
}

// handleInterviewReview generates and stores AI feedback for a practice session item.
// EntityID is the practice_session_id. The position of the item to review is taken
// from p.Params["position"] (float64 from JSON). If not provided, the first
// unanswered-but-answered item without feedback is processed.
func (h *LLMHandler) handleInterviewReview(ctx context.Context, job jobs.Job, p LLMPayload) error {
	// Fetch the session (an assessment_attempts row, see practice.Repo.CreateSession)
	// to verify ownership and org_id for tenant isolation.
	var sessionOrgID *string
	err := h.pool.QueryRow(ctx,
		`SELECT org_id FROM assessment_attempts WHERE id = $1`, p.EntityID,
	).Scan(&sessionOrgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("handlers.llm: interview_review: session %s not found", p.EntityID)
		}
		return fmt.Errorf("handlers.llm: interview_review: fetch session %s: %w", p.EntityID, err)
	}

	// Tenant isolation.
	if err := requireOrgScope(job, sessionOrgID, "interview_review", fmt.Sprintf("session %s", p.EntityID)); err != nil {
		return err
	}

	// Determine which item to review.
	// Params["position"] optionally pins a specific item; otherwise pick the first
	// pending item (answered but no feedback).
	var itemID, questionText, userAnswer string
	if posRaw, ok := p.Params["position"]; ok {
		pos := int(posRaw.(float64))
		err = h.pool.QueryRow(ctx,
			`SELECT aa.id, aa.answer->>'question_text', aa.answer->>'user_answer'
			 FROM attempt_answers aa
			 JOIN assessment_questions aq ON aq.id = aa.assessment_question_id
			 WHERE aa.attempt_id = $1 AND aq.position = $2
			   AND aa.answer ? 'user_answer' AND aa.evaluated_at IS NULL`,
			p.EntityID, pos,
		).Scan(&itemID, &questionText, &userAnswer)
	} else {
		err = h.pool.QueryRow(ctx,
			`SELECT aa.id, aa.answer->>'question_text', aa.answer->>'user_answer'
			 FROM attempt_answers aa
			 JOIN assessment_questions aq ON aq.id = aa.assessment_question_id
			 WHERE aa.attempt_id = $1
			   AND aa.answer ? 'user_answer' AND aa.evaluated_at IS NULL
			 ORDER BY aq.position
			 LIMIT 1`,
			p.EntityID,
		).Scan(&itemID, &questionText, &userAnswer)
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Idempotency: feedback already stored or no answered item pending review.
			slog.InfoContext(ctx, "handlers.llm: interview_review: no pending items, skipping",
				"session_id", p.EntityID)
			return nil
		}
		return fmt.Errorf("handlers.llm: interview_review: fetch pending item (session %s): %w", p.EntityID, err)
	}

	if !h.ai.Available() {
		return fmt.Errorf("handlers.llm: interview_review: AI provider not available")
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()

	userPrompt := fmt.Sprintf("Question: %s\n\nCandidate's answer: %s",
		questionText, ai.SanitizeAnswer(userAnswer))

	resp, err := h.ai.Complete(llmCtx, ai.CompletionRequest{
		Feature:      "handlers.handleInterviewReview",
		SystemPrompt: ai.InterviewReviewSystemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    1024,
		Temperature:  0.3,
		JSONMode:     true,
	})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return fmt.Errorf("handlers.llm: interview_review: AI timed out (item %s): %w", itemID, err)
		}
		return fmt.Errorf("handlers.llm: interview_review: AI call (item %s): %w", itemID, err)
	}

	// Validate JSON is parseable before storing.
	var feedbackCheck map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &feedbackCheck); err != nil {
		return fmt.Errorf("handlers.llm: interview_review: parse AI response (item %s): %w", itemID, err)
	}

	// Inject the model name into the stored JSON.
	feedbackCheck["model"] = resp.Model
	feedbackRaw, err := json.Marshal(feedbackCheck)
	if err != nil {
		return fmt.Errorf("handlers.llm: interview_review: re-marshal feedback (item %s): %w", itemID, err)
	}

	// Store feedback — only if feedback_at is still NULL (guard against concurrent runs).
	tag, err := h.pool.Exec(ctx,
		`UPDATE attempt_answers
		 SET ai_feedback = $1, evaluated_at = now()
		 WHERE id = $2 AND evaluated_at IS NULL`,
		feedbackRaw, itemID,
	)
	if err != nil {
		return fmt.Errorf("handlers.llm: interview_review: save feedback (item %s): %w", itemID, err)
	}
	if tag.RowsAffected() == 0 {
		// Another worker already stored feedback — idempotent success.
		slog.InfoContext(ctx, "handlers.llm: interview_review: feedback already stored by concurrent worker",
			"item_id", itemID)
		return nil
	}

	slog.InfoContext(ctx, "handlers.llm: interview review stored",
		"session_id", p.EntityID,
		"item_id", itemID,
		"model", resp.Model)
	return nil
}

// handleRoadmapGenerate generates and stores an AI personalized learning
// roadmap (phases -> milestones -> modules, stored as grouped path items) for
// the roadmap path at EntityID. The AI is called once: a roadmap that is no
// longer 'generating' (finished by an earlier attempt, archived, deleted) is
// skipped, and ReplaceTree only applies while the status is still 'generating',
// so a job retry can never overwrite a finished roadmap.
func (h *LLMHandler) handleRoadmapGenerate(ctx context.Context, job jobs.Job, p LLMPayload) error {
	repo := paths.NewRepo(h.pool)

	rm, err := repo.GetPath(ctx, p.EntityID, "")
	if err != nil {
		if errors.Is(err, paths.ErrNotFound) {
			slog.InfoContext(ctx, "handlers.llm: roadmap_generate: roadmap not found or deleted, skipping",
				"roadmap_id", p.EntityID)
			return nil
		}
		return fmt.Errorf("handlers.llm: roadmap_generate: fetch roadmap %s: %w", p.EntityID, err)
	}
	if rm.Status != paths.StatusGenerating {
		slog.InfoContext(ctx, "handlers.llm: roadmap_generate: not awaiting generation, skipping",
			"roadmap_id", p.EntityID)
		return nil
	}

	// fail records the failure on the roadmap and returns a non-retryable error: every attempt past this
	// point either paid for an AI call or can never succeed, and the user retries via Regenerate.
	fail := func(reason string, cause error) error {
		if markErr := markGenerationFailed(ctx, repo.MarkFailed, rm.ID, reason); markErr != nil {
			return fmt.Errorf("handlers.llm: roadmap_generate: mark failed (roadmap %s): %w", p.EntityID, markErr)
		}
		return jobs.Permanent(fmt.Errorf("handlers.llm: roadmap_generate (roadmap %s): %w", p.EntityID, cause))
	}

	// Tenant isolation: if the job is scoped to an org, verify the roadmap belongs to it.
	if err := requireOrgScope(job, rm.OrgID, "roadmap_generate", fmt.Sprintf("roadmap %s", p.EntityID)); err != nil {
		return fail("Could not start generation. Please try regenerating.", err)
	}

	if !h.ai.Available() {
		if err := markGenerationFailed(ctx, repo.MarkFailed, rm.ID, "AI provider not available"); err != nil {
			return fmt.Errorf("handlers.llm: roadmap_generate: mark failed (roadmap %s): %w", p.EntityID, err)
		}
		return nil
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()

	resp, err := h.ai.Complete(llmCtx, ai.CompletionRequest{
		Feature:      "handlers.handleRoadmapGenerate",
		SystemPrompt: ai.RoadmapSystemPrompt,
		UserPrompt:   buildRoadmapPrompt(rm),
		MaxTokens:    4096,
		JSONMode:     true,
	})
	if err != nil {
		reason := "AI generation failed. Please try regenerating."
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			reason = "AI generation timed out. Please try regenerating."
		}
		return fail(reason, err)
	}

	// Matching and the tree write get their own budget: the AI call may have used up most of the job's.
	wctx, wcancel := context.WithTimeout(context.WithoutCancel(ctx), roadmapPersistTimeout)
	defer wcancel()

	tree, err := paths.ParseAndMatchGenerated(wctx, h.pool, rm.OrgID, []byte(resp.Content))
	if err != nil {
		reason := "Could not match the roadmap to the catalog. Please try regenerating."
		if errors.Is(err, paths.ErrGeneratedInvalid) {
			reason = "Could not parse the generated roadmap. Please try regenerating."
		}
		return fail(reason, err)
	}

	applied, err := repo.ReplaceTree(wctx, rm.ID, tree)
	if err != nil {
		return fail("Could not save the generated roadmap. Please try regenerating.", err)
	}
	if !applied {
		slog.InfoContext(ctx, "handlers.llm: roadmap_generate: roadmap no longer generating, result discarded",
			"roadmap_id", rm.ID)
		return nil
	}

	slog.InfoContext(ctx, "handlers.llm: roadmap generated and stored",
		"roadmap_id", rm.ID, "model", resp.Model)
	return nil
}

// handleRevisionPlanGenerate generates and stores an AI revision plan (ranked
// weak topics) for the revision_plans row at EntityID, reading the target
// user's actual per-course performance signals (lesson reflections +
// knowledge-check accuracy) as the only input the model is given to reason
// from. Idempotent like handleRoadmapGenerate: ReplaceTopics
// deletes-then-reinserts, so a job retry or a user-triggered regenerate is
// safe to re-run.
func (h *LLMHandler) handleRevisionPlanGenerate(ctx context.Context, job jobs.Job, p LLMPayload) error {
	repo := revisionplan.NewRepo(h.pool)

	plan, err := repo.GetByID(ctx, p.EntityID)
	if err != nil {
		if errors.Is(err, revisionplan.ErrNotFound) {
			slog.InfoContext(ctx, "handlers.llm: revision_plan_generate: plan not found, skipping",
				"revision_plan_id", p.EntityID)
			return nil
		}
		return fmt.Errorf("handlers.llm: revision_plan_generate: fetch plan %s: %w", p.EntityID, err)
	}

	// Tenant isolation: if the job is scoped to an org, verify the plan belongs to it.
	if err := requireOrgScope(job, &plan.OrgID, "revision_plan_generate", fmt.Sprintf("plan %s", p.EntityID)); err != nil {
		return err
	}

	if !h.ai.Available() {
		if err := markGenerationFailed(ctx, repo.MarkFailed, plan.ID, "AI provider not available"); err != nil {
			return fmt.Errorf("handlers.llm: revision_plan_generate: mark failed (plan %s): %w", p.EntityID, err)
		}
		return nil
	}

	signals, err := repo.GatherSignals(ctx, plan.UserID, plan.CourseID)
	if err != nil {
		return fmt.Errorf("handlers.llm: revision_plan_generate: gather signals (plan %s): %w", p.EntityID, err)
	}
	validModuleIDs := make(map[string]bool, len(signals.Modules))
	for _, m := range signals.Modules {
		validModuleIDs[m.ModuleID] = true
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()

	resp, err := h.ai.Complete(llmCtx, ai.CompletionRequest{
		Feature:      "handlers.handleRevisionPlanGenerate",
		SystemPrompt: ai.RevisionPlanSystemPrompt,
		UserPrompt:   revisionplan.BuildPrompt(signals),
		MaxTokens:    2048,
		JSONMode:     true,
	})
	if err != nil {
		reason := "AI generation failed. Please try again."
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			reason = "AI generation timed out. Please try again."
		}
		if markErr := markGenerationFailed(ctx, repo.MarkFailed, plan.ID, reason); markErr != nil {
			return fmt.Errorf("handlers.llm: revision_plan_generate: mark failed (plan %s): %w", p.EntityID, markErr)
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return fmt.Errorf("handlers.llm: revision_plan_generate: AI timed out (plan %s): %w", p.EntityID, err)
		}
		return fmt.Errorf("handlers.llm: revision_plan_generate: AI call (plan %s): %w", p.EntityID, err)
	}

	topics, err := revisionplan.ParseTopics(resp.Content, validModuleIDs)
	if err != nil {
		if markErr := markGenerationFailed(ctx, repo.MarkFailed, plan.ID, "Could not parse the generated plan. Please try again."); markErr != nil {
			return fmt.Errorf("handlers.llm: revision_plan_generate: mark failed (plan %s): %w", p.EntityID, markErr)
		}
		return fmt.Errorf("handlers.llm: revision_plan_generate: %w", err)
	}

	if err := repo.ReplaceTopics(ctx, plan.ID, topics); err != nil {
		return fmt.Errorf("handlers.llm: revision_plan_generate: persist topics (plan %s): %w", p.EntityID, err)
	}

	slog.InfoContext(ctx, "handlers.llm: revision plan generated and stored",
		"revision_plan_id", plan.ID, "topics", len(topics), "model", resp.Model)
	return nil
}

// handleAnnotationCardGenerate rewrites the naive templated front/back on the
// SRS card auto-created for a mistake or highlight annotation into an
// AI-authored flashcard. EntityID is the annotation's learning_annotations id;
// the card is looked up by annotation_id rather than passed in the payload, so
// a stale/replayed job always targets whatever card currently exists. The
// prompt is chosen by annotation_type. One AI call per annotation: the
// annotation's meta.card_ai flag is checked first and set in the same
// transaction as the card rewrite. The templated card already works on its
// own, so an unavailable AI provider is a no-op skip, not a failure.
func (h *LLMHandler) handleAnnotationCardGenerate(ctx context.Context, p LLMPayload) error {
	var annotationType, text string
	var meta map[string]any
	err := h.pool.QueryRow(ctx,
		`SELECT annotation_type, text, meta FROM learning_annotations
		 WHERE id = $1 AND annotation_type IN ('mistake', 'highlight')`, p.EntityID,
	).Scan(&annotationType, &text, &meta)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.InfoContext(ctx, "handlers.llm: annotation_card_generate: annotation not found, skipping",
				"annotation_id", p.EntityID)
			return nil
		}
		return fmt.Errorf("handlers.llm: annotation_card_generate: fetch annotation %s: %w", p.EntityID, err)
	}
	if done, _ := meta[annotationCardAIKey].(bool); done {
		return nil
	}

	var cardID string
	err = h.pool.QueryRow(ctx,
		`SELECT id FROM srs_items WHERE annotation_id = $1`, p.EntityID,
	).Scan(&cardID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			slog.InfoContext(ctx, "handlers.llm: annotation_card_generate: card not found (deleted?), skipping",
				"annotation_id", p.EntityID)
			return nil
		}
		return fmt.Errorf("handlers.llm: annotation_card_generate: fetch card for annotation %s: %w", p.EntityID, err)
	}

	if !h.ai.Available() {
		slog.InfoContext(ctx, "handlers.llm: annotation_card_generate: AI provider not available, leaving templated card as-is",
			"annotation_id", p.EntityID)
		return nil
	}

	systemPrompt, userPrompt := ai.HighlightCardSystemPrompt, "Passage: "+ai.SanitizeTopic(text, 2000)
	if annotationType == "mistake" {
		category, _ := meta["category"].(string)
		corrected, _ := meta["corrected_text"].(string)
		systemPrompt = ai.MistakeCardSystemPrompt
		userPrompt = fmt.Sprintf("Category: %s\nOriginal (incorrect): %s\nCorrected: %s",
			category, ai.SanitizeAnswer(text), ai.SanitizeAnswer(corrected))
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()

	resp, err := h.ai.Complete(llmCtx, ai.CompletionRequest{
		Feature:      "handlers.handleAnnotationCardGenerate",
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    512,
		Temperature:  0.4,
		JSONMode:     true,
	})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return fmt.Errorf("handlers.llm: annotation_card_generate: AI timed out (annotation %s): %w", p.EntityID, err)
		}
		return fmt.Errorf("handlers.llm: annotation_card_generate: AI call (annotation %s): %w", p.EntityID, err)
	}

	var card struct {
		Front string `json:"front"`
		Back  string `json:"back"`
	}
	if err := json.Unmarshal([]byte(resp.Content), &card); err != nil {
		return fmt.Errorf("handlers.llm: annotation_card_generate: parse AI response (annotation %s): %w", p.EntityID, err)
	}
	card.Front = strings.TrimSpace(card.Front)
	card.Back = strings.TrimSpace(card.Back)
	if card.Front == "" || card.Back == "" {
		return fmt.Errorf("handlers.llm: annotation_card_generate: AI returned empty front/back (annotation %s)", p.EntityID)
	}

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("handlers.llm: annotation_card_generate: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	if _, err := tx.Exec(ctx,
		`UPDATE srs_items SET front = $1, back = $2 WHERE id = $3`,
		card.Front, card.Back, cardID,
	); err != nil {
		return fmt.Errorf("handlers.llm: annotation_card_generate: save card %s: %w", cardID, err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE learning_annotations SET meta = meta || jsonb_build_object($2::text, true) WHERE id = $1`,
		p.EntityID, annotationCardAIKey,
	); err != nil {
		return fmt.Errorf("handlers.llm: annotation_card_generate: mark annotation %s: %w", p.EntityID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("handlers.llm: annotation_card_generate: commit: %w", err)
	}

	slog.InfoContext(ctx, "handlers.llm: annotation card generated and stored",
		"annotation_id", p.EntityID, "card_id", cardID, "model", resp.Model)
	return nil
}

// buildRoadmapPrompt turns a roadmap's stored inputs into the user prompt for
// ai.RoadmapSystemPrompt. All free-text fields are sanitized the same way as
// every other user-supplied AI input in this file (ai.SanitizeTopic).
func buildRoadmapPrompt(rm paths.Path) string {
	var b strings.Builder
	if rm.GoalDescription != nil {
		fmt.Fprintf(&b, "Goal: %s\n", ai.SanitizeTopic(*rm.GoalDescription, 2000))
	}
	if rm.TargetRole != nil && *rm.TargetRole != "" {
		fmt.Fprintf(&b, "Target role: %s\n", ai.SanitizeTopic(*rm.TargetRole, 200))
	}
	if rm.SkillLevel != nil && *rm.SkillLevel != "" {
		fmt.Fprintf(&b, "Current skill level: %s\n", ai.SanitizeTopic(*rm.SkillLevel, 100))
	}
	if rm.TimeframeWeeks != nil && *rm.TimeframeWeeks > 0 {
		fmt.Fprintf(&b, "Target timeframe: %d weeks (%d days)\n", *rm.TimeframeWeeks, *rm.TimeframeWeeks*7)
	}
	if len(rm.FocusAreas) > 0 {
		fmt.Fprintf(&b, "Focus areas: %s\n", ai.SanitizeTopic(strings.Join(rm.FocusAreas, ", "), 500))
	}
	return b.String()
}

// NewRoadmapDeadHook builds the dead-letter hook for HandlerLLM jobs. HandlerLLM is shared by several
// tasks, so it acts only on roadmap_generate: a job that dies (timeout, crash, retries exhausted) before
// reporting back must not leave the roadmap spinning in "generating". A dead job whose roadmap has since
// been regenerated (a newer job is live) is ignored, so a late hook never fails the newer run.
func NewRoadmapDeadHook(pool *pgxpool.Pool) jobs.DeadLetterHook {
	repo := paths.NewRepo(pool)
	return func(ctx context.Context, job jobs.Job) {
		var p LLMPayload
		if err := json.Unmarshal(job.Payload, &p); err != nil || p.Task != "roadmap_generate" || p.EntityID == "" {
			return
		}
		if err := repo.MarkFailedIfIdle(ctx, p.EntityID, "Generation did not finish. Please try regenerating."); err != nil {
			slog.ErrorContext(ctx, "handlers.llm: roadmap dead hook: mark failed", "roadmap_id", p.EntityID, "error", err)
		}
	}
}
