package aidraft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/courses"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	statusReview    = "review"
	statusPublished = "published"

	maxTopicChars   = 1000
	maxSourceChars  = 30000
	maxInstructions = 2000
	maxTokens       = 8000
	reviewTokens    = 300
	temperature     = 0.4
)

var (
	ErrNotFound    = errors.New("aidraft: not found")
	ErrPublished   = errors.New("aidraft: already published")
	ErrFlagged     = errors.New("aidraft: flagged content needs confirmation")
	ErrNoUndo      = errors.New("aidraft: nothing to undo")
	ErrUnavailable = errors.New("aidraft: ai is not configured")
	ErrBadOutput   = errors.New("aidraft: the model returned invalid content")
	ErrUnverified  = errors.New("aidraft: the solution does not pass its own tests")
)

type FieldError map[string]string

func (FieldError) Error() string { return "aidraft: invalid input" }

type Draft struct {
	ID        string          `json:"id" db:"id"`
	Kind      string          `json:"kind" db:"kind"`
	Request   Request         `json:"request" db:"request"`
	Content   json.RawMessage `json:"content" db:"content"`
	CanUndo   bool            `json:"can_undo" db:"can_undo"`
	Warnings  []string        `json:"warnings" db:"warnings"`
	Flagged   bool            `json:"flagged" db:"flagged"`
	Status    string          `json:"status" db:"status"`
	Result    json.RawMessage `json:"result" db:"result"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt time.Time       `json:"updated_at" db:"updated_at"`
}

const draftSQL = `SELECT id::text, kind, request, content, previous IS NOT NULL AS can_undo, warnings, flagged, status, result, created_at, updated_at FROM ai_drafts`

type Service struct {
	pool *pgxpool.Pool
	ai   llm.LLMProvider
	exec assessment.CodeExecutor
}

func NewService(pool *pgxpool.Pool, ai llm.LLMProvider, exec assessment.CodeExecutor) *Service {
	return &Service{pool: pool, ai: ai, exec: exec}
}

func (r *Request) validate() error {
	f := FieldError{}
	r.Topic = llm.SanitizeTopic(r.Topic, maxTopicChars)
	if r.Topic == "" {
		f["topic"] = "Describe what you need."
	}
	if r.Difficulty == "" {
		r.Difficulty = "intermediate"
	}
	if !slices.Contains(difficulties, r.Difficulty) {
		f["difficulty"] = "Choose a difficulty."
	}
	switch r.Kind {
	case KindQuestions, KindOutline:
		if r.Count < 1 || r.Count > maxQuestions {
			f["count"] = "Use 1 to 20."
		}
	case KindCoding:
		if !slices.Contains(languages, r.Language) {
			f["language"] = "Choose a language."
		}
	case KindLab:
	default:
		f["kind"] = "Choose what to draft."
	}
	if r.ModuleID != "" && uuid.Validate(r.ModuleID) != nil {
		f["module_id"] = "Choose a lesson."
	}
	if len(f) > 0 {
		return f
	}
	return nil
}

func (s *Service) source(ctx context.Context, orgID, moduleID string) (string, error) {
	if moduleID == "" {
		return "", nil
	}
	var title, body string
	err := s.pool.QueryRow(ctx,
		`SELECT cm.title, left(COALESCE(cm.content_body, ''), $3) FROM course_modules cm JOIN courses c ON c.id = cm.course_id AND c.org_id = $2
		 WHERE cm.id = $1 AND cm.deleted_at IS NULL`, moduleID, orgID, maxSourceChars).Scan(&title, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("aidraft: lesson: %w", err)
	}
	if strings.TrimSpace(body) == "" {
		return "", FieldError{"module_id": "This lesson has no text to work from."}
	}
	return title + "\n\n" + body, nil
}

func (s *Service) complete(ctx context.Context, kind, prompt string) (json.RawMessage, error) {
	if !s.ai.Available() {
		return nil, ErrUnavailable
	}
	resp, err := s.ai.Complete(ctx, llm.CompletionRequest{
		Feature: "aidraft." + kind, SystemPrompt: systemPrompts[kind], UserPrompt: prompt, MaxTokens: maxTokens, Temperature: temperature, JSONMode: true,
	})
	if err != nil {
		return nil, fmt.Errorf("aidraft: complete: %w", err)
	}
	clean, err := normalize(kind, []byte(resp.Content))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadOutput, err)
	}
	return clean, nil
}

func (s *Service) review(ctx context.Context, kind string, content json.RawMessage) (warnings []string, flagged bool) {
	warnings = []string{}
	resp, err := s.ai.Complete(ctx, llm.CompletionRequest{
		Feature: "aidraft.review", SystemPrompt: reviewPrompt, UserPrompt: tag("content", string(content)), MaxTokens: reviewTokens, JSONMode: true,
	})
	var verdict struct {
		Flagged *bool    `json:"flagged"`
		Reasons []string `json:"reasons"`
	}
	if err != nil || json.Unmarshal([]byte(resp.Content), &verdict) != nil || verdict.Flagged == nil {
		slog.WarnContext(ctx, "aidraft: safety check failed", "error", err)
		warnings, flagged = append(warnings, "The safety check could not run. Read everything before you publish."), true
	} else if *verdict.Flagged {
		warnings, flagged = append(warnings, "The safety check flagged this: "+strings.Join(verdict.Reasons, "; ")), true
	}
	if kind == KindLab {
		warnings = append(warnings, "The lab scripts have not run yet. Run mf verify on the downloaded folder before you publish the lab.")
	}
	if kind == KindCoding {
		if w := s.runSolution(ctx, content); w != "" {
			warnings = append(warnings, w)
		}
	}
	return warnings, flagged
}

func (s *Service) runSolution(ctx context.Context, content json.RawMessage) string {
	c, _, err := decode[challenge](content)
	if err != nil {
		return "The solution could not be checked."
	}
	if !s.exec.Available() {
		return "The solution was not run, because code running is off."
	}
	res, err := s.exec.Run(ctx, c.Language, c.Solution, c.content())
	if err != nil {
		slog.WarnContext(ctx, "aidraft: solution run failed", "error", err)
		return "The solution could not be run."
	}
	if res.TestsPassed == res.TestsTotal && res.TestsTotal > 0 {
		return ""
	}
	return fmt.Sprintf("The solution passes %d of %d test cases. Fix the solution or the expected output.", res.TestsPassed, res.TestsTotal)
}

func (c challenge) content() assessment.CodingContent {
	out := assessment.CodingContent{
		Prompt: c.Prompt, Languages: []string{c.Language}, StarterCode: map[string]string{c.Language: c.StarterCode},
		TimeLimitMs: 2000, MemoryLimitKb: 262144, Editorial: "```" + c.Language + "\n" + c.Solution + "\n```", Hints: c.Hints,
	}
	for i, t := range c.TestCases {
		out.TestCases = append(out.TestCases, assessment.TestCase{ID: fmt.Sprintf("t%d", i+1), Stdin: t.Stdin, Expected: t.Expected, Hidden: t.Hidden, Weight: 1})
	}
	return out
}

func (s *Service) Create(ctx context.Context, orgID, userID string, req Request) (Draft, error) {
	if err := req.validate(); err != nil {
		return Draft{}, err
	}
	source, err := s.source(ctx, orgID, req.ModuleID)
	if err != nil {
		return Draft{}, err
	}
	content, err := s.complete(ctx, req.Kind, createPrompt(req, source))
	if err != nil {
		return Draft{}, err
	}
	warnings, flagged := s.review(ctx, req.Kind, content)
	var id string
	if err := s.pool.QueryRow(ctx,
		`INSERT INTO ai_drafts (org_id, user_id, kind, request, content, warnings, flagged) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text`,
		orgID, userID, req.Kind, req, content, warnings, flagged).Scan(&id); err != nil {
		return Draft{}, fmt.Errorf("aidraft: save: %w", err)
	}
	return s.Get(ctx, orgID, userID, id)
}

func (s *Service) Get(ctx context.Context, orgID, userID, id string) (Draft, error) {
	rows, err := s.pool.Query(ctx, draftSQL+` WHERE id = $1 AND org_id = $2 AND user_id = $3`, id, orgID, userID)
	if err != nil {
		return Draft{}, fmt.Errorf("aidraft: get: %w", err)
	}
	d, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Draft])
	if errors.Is(err, pgx.ErrNoRows) {
		return Draft{}, ErrNotFound
	}
	if err != nil {
		return Draft{}, fmt.Errorf("aidraft: get row: %w", err)
	}
	return d, nil
}

func (s *Service) List(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[Draft], error) {
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Draft]{
		Select: draftSQL + ` WHERE org_id = $1 AND user_id = $2`, Args: []any{orgID, userID}, TimeCol: "created_at", IDCol: "id",
		Scan: func(rows pgx.Rows) (Draft, error) { return pgx.RowToStructByName[Draft](rows) },
		Key:  func(d Draft) (time.Time, string) { return d.CreatedAt, d.ID },
	})
}

func (s *Service) save(ctx context.Context, userID string, d Draft, content json.RawMessage, warnings []string, flagged bool) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE ai_drafts SET previous = content, content = $3, warnings = $4, flagged = $5, updated_at = now()
		 WHERE id = $1 AND user_id = $2 AND status = 'review' AND updated_at = $6`, d.ID, userID, content, warnings, flagged, d.UpdatedAt)
	if err != nil {
		return fmt.Errorf("aidraft: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPublished
	}
	return nil
}

func (s *Service) change(ctx context.Context, orgID, userID, id string, next func(Draft) (json.RawMessage, error)) (Draft, error) {
	d, err := s.Get(ctx, orgID, userID, id)
	if err != nil {
		return Draft{}, err
	}
	if d.Status != statusReview {
		return Draft{}, ErrPublished
	}
	content, err := next(d)
	if err != nil {
		return Draft{}, err
	}
	warnings, flagged := s.review(ctx, d.Kind, content)
	if err := s.save(ctx, userID, d, content, warnings, flagged); err != nil {
		return Draft{}, err
	}
	return s.Get(ctx, orgID, userID, id)
}

func (s *Service) Refine(ctx context.Context, orgID, userID, id, instructions string) (Draft, error) {
	instructions = llm.SanitizeTopic(instructions, maxInstructions)
	if instructions == "" {
		return Draft{}, FieldError{"instructions": "Say what to change."}
	}
	return s.change(ctx, orgID, userID, id, func(d Draft) (json.RawMessage, error) {
		return s.complete(ctx, d.Kind, refinePrompt(string(d.Content), instructions))
	})
}

func (s *Service) Edit(ctx context.Context, orgID, userID, id string, content json.RawMessage) (Draft, error) {
	return s.change(ctx, orgID, userID, id, func(d Draft) (json.RawMessage, error) {
		clean, err := normalize(d.Kind, content)
		var invalid InvalidError
		if errors.As(err, &invalid) {
			return nil, FieldError{"content": "Can't save: " + invalid.Reason + "."}
		}
		return clean, err
	})
}

func (s *Service) Undo(ctx context.Context, orgID, userID, id string) (Draft, error) {
	return s.change(ctx, orgID, userID, id, func(d Draft) (json.RawMessage, error) {
		if !d.CanUndo {
			return nil, ErrNoUndo
		}
		var previous json.RawMessage
		if err := s.pool.QueryRow(ctx, `SELECT previous FROM ai_drafts WHERE id = $1`, id).Scan(&previous); err != nil {
			return nil, fmt.Errorf("aidraft: previous version: %w", err)
		}
		return previous, nil
	})
}

func (s *Service) Delete(ctx context.Context, orgID, userID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM ai_drafts WHERE id = $1 AND org_id = $2 AND user_id = $3`, id, orgID, userID)
	if err != nil {
		return fmt.Errorf("aidraft: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type Result struct {
	QuestionIDs []string `json:"question_ids,omitempty"`
	CourseID    string   `json:"course_id,omitempty"`
	CourseSlug  string   `json:"course_slug,omitempty"`
}

func (s *Service) Publish(ctx context.Context, orgID, userID, id string, acceptWarnings bool) (Draft, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var kind, status string
		var content json.RawMessage
		var flagged bool
		var warnings []string
		err := tx.QueryRow(ctx, `SELECT kind, status, content, flagged, warnings FROM ai_drafts WHERE id = $1 AND org_id = $2 AND user_id = $3 FOR UPDATE`, id, orgID, userID).
			Scan(&kind, &status, &content, &flagged, &warnings)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("aidraft: lock: %w", err)
		}
		if status != statusReview {
			return ErrPublished
		}
		if flagged && !acceptWarnings {
			return ErrFlagged
		}
		if kind == KindCoding && len(warnings) > 0 && !acceptWarnings {
			return ErrUnverified
		}
		var out Result
		switch kind {
		case KindQuestions:
			out, err = publishQuestions(ctx, tx, orgID, userID, content)
		case KindCoding:
			out, err = publishCoding(ctx, tx, orgID, userID, content)
		case KindOutline:
			out, err = publishOutline(ctx, tx, orgID, userID, content)
		default:
			return FieldError{"kind": "Download the lab folder and add it to your course content."}
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE ai_drafts SET status = $2, result = $3, previous = NULL, updated_at = now() WHERE id = $1`, id, statusPublished, out); err != nil {
			return fmt.Errorf("aidraft: mark published: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state) VALUES ($1, $2, 'ai_draft.published', 'ai_draft', $3, $4)`,
			orgID, userID, id, map[string]any{"kind": kind, "flagged": flagged, "warnings": warnings}); err != nil {
			return fmt.Errorf("aidraft: audit: %w", err)
		}
		return nil
	})
	if err != nil {
		return Draft{}, err
	}
	return s.Get(ctx, orgID, userID, id)
}

func addQuestion(ctx context.Context, tx pgx.Tx, q assessment.Question, content any) (string, error) {
	raw, err := json.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("aidraft: encode question: %w", err)
	}
	q, clean, fields := assessment.ValidateQuestion(q, raw)
	if len(fields) > 0 {
		return "", FieldError(fields)
	}
	saved, err := assessment.CreateQuestionTx(ctx, tx, q, clean)
	if err != nil {
		return "", fmt.Errorf("aidraft: create question: %w", err)
	}
	return saved.ID, nil
}

func publishQuestions(ctx context.Context, tx pgx.Tx, orgID, userID string, content json.RawMessage) (Result, error) {
	set, _, err := decode[questionSet](content)
	if err != nil {
		return Result{}, err
	}
	var out Result
	for _, m := range set.Questions {
		id, err := addQuestion(ctx, tx, assessment.Question{OrgID: orgID, CreatedBy: userID, Type: assessment.QuestionTypeMCQ, Title: m.Title, Difficulty: m.Difficulty, Tags: m.Tags},
			assessment.MCQContent{Prompt: m.Prompt, Multiple: m.Multiple, Options: m.Options, Explanation: m.Explanation})
		if err != nil {
			return Result{}, err
		}
		out.QuestionIDs = append(out.QuestionIDs, id)
	}
	return out, nil
}

func publishCoding(ctx context.Context, tx pgx.Tx, orgID, userID string, content json.RawMessage) (Result, error) {
	c, _, err := decode[challenge](content)
	if err != nil {
		return Result{}, err
	}
	id, err := addQuestion(ctx, tx, assessment.Question{OrgID: orgID, CreatedBy: userID, Type: assessment.QuestionTypeCoding, Title: c.Title, Difficulty: c.Difficulty, Tags: c.Tags, DefaultPoints: 10}, c.content())
	return Result{QuestionIDs: []string{id}}, err
}

func publishOutline(ctx context.Context, tx pgx.Tx, orgID, userID string, content json.RawMessage) (Result, error) {
	o, _, err := decode[outline](content)
	if err != nil {
		return Result{}, err
	}
	lessons, minutes := []courses.ImportLesson{}, 0
	for _, s := range o.Sections {
		for _, l := range s.Lessons {
			lessons = append(lessons, courses.ImportLesson{Section: strings.TrimSpace(s.Title), Title: strings.TrimSpace(l.Title), Content: l.Summary, EstimatedMinutes: &l.EstimatedMinutes})
			minutes += l.EstimatedMinutes
		}
	}
	title, hours := strings.TrimSpace(o.Title), max(1, math.Round(float64(minutes)/60))
	c, err := courses.CreateCourseTx(ctx, tx, courses.Course{
		OrgID: orgID, CreatorID: userID, Title: title, Slug: courses.Slugify(title), Description: &o.Description, Difficulty: o.Difficulty,
		Tags: []string{}, Status: courses.StatusDraft, IsFree: true, EstimatedHours: &hours, PPPEnabled: true,
	})
	if err != nil {
		return Result{}, fmt.Errorf("aidraft: create course: %w", err)
	}
	if _, err := courses.ImportLessonsTx(ctx, tx, orgID, c.ID, lessons, true); err != nil {
		return Result{}, fmt.Errorf("aidraft: add lessons: %w", err)
	}
	return Result{CourseID: c.ID, CourseSlug: c.Slug}, nil
}

func (s *Service) LabArchive(ctx context.Context, orgID, userID, id string) ([]byte, error) {
	d, err := s.Get(ctx, orgID, userID, id)
	if err != nil {
		return nil, err
	}
	if d.Kind != KindLab {
		return nil, ErrNotFound
	}
	l, _, err := decode[lab](d.Content)
	if err != nil {
		return nil, err
	}
	return labBundle(l)
}
