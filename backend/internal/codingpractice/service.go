package codingpractice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/codesim"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/rewards"
)

const (
	statusAccepted     = "accepted"
	statusWrongAnswer  = "wrong_answer"
	statusCompileError = "compile_error"

	runStatusError = "error"

	historyLimit = 20

	minStandingSolvers = 5

	estimateFullAttempts  = 20
	estimateMaxConfidence = 0.95

	listLimit = 100
)

var (
	errProblemNotFound = errors.New("codingpractice: problem not found")
	errBadLanguage     = errors.New("codingpractice: language not offered for this problem")
)

type LastSubmission struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type Problem struct {
	ID             string           `json:"id"`
	Title          string           `json:"title"`
	Difficulty     string           `json:"difficulty"`
	Content        map[string]any   `json:"content"`
	Solved         bool             `json:"solved"`
	Bookmarked     bool             `json:"bookmarked"`
	LastSubmission *LastSubmission  `json:"last_submission"`
	Success        *SuccessEstimate `json:"success_estimate,omitempty"`
	Hints          *HintView        `json:"hints,omitempty"`
	Editorial      *EditorialView   `json:"editorial,omitempty"`
}

type SuccessEstimate struct {
	Probability float64 `json:"probability"`
	Confidence  float64 `json:"confidence"`
	Attempts    int     `json:"attempts"`
}

type Submission struct {
	ID          string    `json:"id"`
	Language    string    `json:"language"`
	Code        string    `json:"code"`
	Status      string    `json:"status"`
	TestsPassed int       `json:"tests_passed"`
	TestsTotal  int       `json:"tests_total"`
	RuntimeMs   int       `json:"runtime_ms"`
	CreatedAt   time.Time `json:"created_at"`
}

type SubmitResult struct {
	Result          assessment.RunResult `json:"result"`
	Verdict         string               `json:"verdict"`
	Solved          bool                 `json:"solved"`
	ModuleCompleted bool                 `json:"module_completed"`
	PointsEarned    int                  `json:"points_earned"`
	Standing        *Standing            `json:"standing,omitempty"`
}

type Standing struct {
	Solvers         int  `json:"solvers"`
	RuntimeBeatsPct *int `json:"runtime_beats_pct,omitempty"`
	MemoryBeatsPct  *int `json:"memory_beats_pct,omitempty"`
}

type learner struct{ orgID, userID string }

type problemRow struct {
	id, moduleID, courseID string
	content                assessment.CodingContent
}

type service struct {
	pool    *pgxpool.Pool
	courses *courses.Service
	authz   *authz.Service
	rewards *rewards.Service
	exec    assessment.CodeExecutor
	timeout time.Duration
	cache   runCache
	similar float64
}

func newService(pool *pgxpool.Pool, rdb *redis.Client, coursesSvc *courses.Service, rewardsSvc *rewards.Service, cfg *config.Config) *service {
	return &service{pool: pool, courses: coursesSvc, rewards: rewardsSvc, exec: assessment.NewExecutor(cfg), timeout: cfg.Judge0Timeout,
		cache: runCache{rdb: rdb, version: cfg.AppVersion}, similar: cfg.SimilarityThreshold}
}

func (s *service) list(ctx context.Context, l learner, moduleID string) ([]Problem, error) {
	if _, err := uuid.Parse(moduleID); err != nil {
		return nil, courses.ErrNotFound
	}
	if _, err := s.courses.CheckModuleAccess(ctx, l.orgID, l.userID, moduleID); err != nil {
		return nil, fmt.Errorf("codingpractice.list: %w", err)
	}
	reviewer, err := s.isReviewer(ctx, l)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT p.id, p.title, p.difficulty, p.content,
		        EXISTS (SELECT 1 FROM coding_problem_submissions a
		                WHERE a.problem_id = p.id AND a.user_id = $2 AND a.org_id = $3 AND a.status = $4),
		        last.language, last.source_code,
		        EXISTS (SELECT 1 FROM coding_problem_bookmarks b
		                WHERE b.problem_id = p.id AND b.user_id = $2 AND b.org_id = $3),
		        topic.accepted, topic.attempts,
		        COALESCE(help.hints_revealed, 0), help.gave_up_at IS NOT NULL, help.helped_at IS NOT NULL,
		        (SELECT COUNT(*) FROM coding_problem_submissions m
		          WHERE m.problem_id = p.id AND m.user_id = $2 AND m.org_id = $3)
		 FROM coding_problems p
		 LEFT JOIN coding_problem_help help ON help.problem_id = p.id AND help.user_id = $2 AND help.org_id = $3
		 LEFT JOIN LATERAL (SELECT COUNT(*) FILTER (WHERE s.status = $4) AS accepted, COUNT(*) AS attempts
		                      FROM coding_problem_submissions s
		                      JOIN coding_problems q ON q.id = s.problem_id
		                     WHERE q.module_id = p.module_id AND s.problem_id <> p.id
		                       AND s.user_id = $2 AND s.org_id = $3) topic ON true
		 LEFT JOIN LATERAL (SELECT language, source_code FROM coding_problem_submissions
		                    WHERE problem_id = p.id AND user_id = $2 AND org_id = $3
		                    ORDER BY created_at DESC LIMIT 1) last ON true
		 WHERE p.module_id = $1 AND p.retired_at IS NULL
		 ORDER BY p.position, p.id LIMIT $5`,
		moduleID, l.userID, l.orgID, statusAccepted, listLimit)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.list: %w", err)
	}
	defer rows.Close()
	out := []Problem{}
	for rows.Next() {
		var p Problem
		var raw []byte
		var language, code *string
		var accepted, attempts int
		help := helpState{reviewer: reviewer}
		if err := rows.Scan(&p.ID, &p.Title, &p.Difficulty, &raw, &p.Solved, &language, &code, &p.Bookmarked, &accepted, &attempts,
			&help.hintsRevealed, &help.gaveUp, &help.helped, &help.attempts); err != nil {
			return nil, fmt.Errorf("codingpractice.list: scan: %w", err)
		}
		var content assessment.CodingContent
		if err := json.Unmarshal(raw, &content); err != nil {
			return nil, fmt.Errorf("codingpractice.list: decode %s: %w", p.ID, err)
		}
		p.Content = assessment.StudentCodingView(content)
		if language != nil && code != nil {
			p.LastSubmission = &LastSubmission{Language: *language, Code: *code}
		}
		p.Success = estimateSuccess(accepted, attempts)
		help.solved = p.Solved
		p.Hints = hintView(content, help.hintsRevealed)
		p.Editorial = editorialView(content, help)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("codingpractice.list: rows: %w", err)
	}
	return out, nil
}

func (s *service) problem(ctx context.Context, l learner, problemID string) (problemRow, error) {
	if _, err := uuid.Parse(problemID); err != nil {
		return problemRow{}, errProblemNotFound
	}
	p := problemRow{id: problemID}
	var raw []byte
	err := s.pool.QueryRow(ctx,
		`SELECT module_id, content FROM coding_problems WHERE id = $1 AND retired_at IS NULL`, problemID,
	).Scan(&p.moduleID, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return problemRow{}, errProblemNotFound
	}
	if err != nil {
		return problemRow{}, fmt.Errorf("codingpractice.problem: %w", err)
	}
	module, err := s.courses.CheckModuleAccess(ctx, l.orgID, l.userID, p.moduleID)
	if err != nil {
		return problemRow{}, fmt.Errorf("codingpractice.problem: %w", err)
	}
	p.courseID = module.CourseID
	if err := json.Unmarshal(raw, &p.content); err != nil {
		return problemRow{}, fmt.Errorf("codingpractice.problem: decode: %w", err)
	}
	return p, nil
}

func (s *service) history(ctx context.Context, l learner, problemID string) ([]Submission, error) {
	if _, err := s.problem(ctx, l, problemID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id, language, source_code, status, tests_passed, tests_total, runtime_ms, created_at
		 FROM coding_problem_submissions
		 WHERE problem_id = $1 AND user_id = $2 AND org_id = $3
		 ORDER BY created_at DESC LIMIT $4`,
		problemID, l.userID, l.orgID, historyLimit)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.history: %w", err)
	}
	defer rows.Close()
	out := []Submission{}
	for rows.Next() {
		var v Submission
		if err := rows.Scan(&v.ID, &v.Language, &v.Code, &v.Status, &v.TestsPassed, &v.TestsTotal, &v.RuntimeMs, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("codingpractice.history: scan: %w", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("codingpractice.history: rows: %w", err)
	}
	return out, nil
}

func (s *service) execute(ctx context.Context, language, code string, content assessment.CodingContent) (assessment.RunResult, error) {
	if !s.exec.Available() {
		return assessment.RunResult{}, assessment.ErrExecutorUnavailable
	}
	runCtx, cancel := assessment.RunDeadline(ctx, s.timeout)
	defer cancel()
	result, err := s.exec.Run(runCtx, language, code, content)
	if err != nil {
		slog.Error("codingpractice: code engine", "error", err)
		return assessment.RunResult{}, fmt.Errorf("codingpractice.execute: %w: %w", assessment.ErrExecutorUnavailable, err)
	}
	return result, nil
}

func (s *service) run(ctx context.Context, l learner, problemID, language, code string) (assessment.RunResult, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return assessment.RunResult{}, err
	}
	if !slices.Contains(p.content.Languages, language) {
		return assessment.RunResult{}, errBadLanguage
	}
	return s.cachedRun(ctx, l, language, code, p.content.SampleOnly())
}

func (s *service) submit(ctx context.Context, l learner, problemID, language, code string) (SubmitResult, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return SubmitResult{}, err
	}
	if !slices.Contains(p.content.Languages, language) {
		return SubmitResult{}, errBadLanguage
	}
	result, err := s.execute(ctx, language, code, p.content)
	if err != nil {
		return SubmitResult{}, err
	}
	verdict := verdictOf(result)
	redactHidden(&result)
	sub := codesim.Submission{OrgID: l.orgID, QuestionID: p.id, UserID: l.userID, Source: codesim.SourcePractice, Language: language, Code: code}
	if err := s.saveSubmission(ctx, verdict, sub, func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx,
			`INSERT INTO coding_problem_submissions
			   (org_id, user_id, problem_id, language, source_code, status, tests_passed, tests_total, runtime_ms, memory_kb)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, 0)) RETURNING id`,
			l.orgID, l.userID, p.id, language, code, verdict, result.TestsPassed, result.TestsTotal, result.RuntimeMs, result.MemoryKb,
		).Scan(&id)
		return id, err
	}); err != nil {
		return SubmitResult{}, fmt.Errorf("codingpractice.submit: save: %w", err)
	}

	out := SubmitResult{Result: result, Verdict: verdict}
	var allSolved bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM coding_problem_submissions
		                WHERE problem_id = $1 AND user_id = $2 AND org_id = $3 AND status = $4),
		        NOT EXISTS (SELECT 1 FROM coding_problems p WHERE p.module_id = $5 AND p.retired_at IS NULL
		                    AND NOT EXISTS (SELECT 1 FROM coding_problem_submissions a
		                                    WHERE a.problem_id = p.id AND a.user_id = $2 AND a.org_id = $3 AND a.status = $4))`,
		p.id, l.userID, l.orgID, statusAccepted, p.moduleID,
	).Scan(&out.Solved, &allSolved); err != nil {
		return SubmitResult{}, fmt.Errorf("codingpractice.submit: progress: %w", err)
	}
	if verdict == statusAccepted {
		if out.Standing, err = s.standing(ctx, l, p.id, language, result); err != nil {
			return SubmitResult{}, err
		}
	}
	if s.rewards != nil && out.Standing != nil && out.Standing.RuntimeBeatsPct != nil && *out.Standing.RuntimeBeatsPct >= rewards.SpeedDemonPct {
		s.rewards.GrantEventBadges(ctx, l.userID, l.orgID, rewards.EventSpeedDemon)
	}
	if verdict == statusAccepted && s.rewards != nil {
		refType := "coding_problem"
		hints, err := s.hintsRevealed(ctx, l, p.id)
		if err != nil {
			return SubmitResult{}, err
		}
		out.PointsEarned = s.rewards.AwardXP(ctx, rewards.AwardXPRequest{
			UserID:    l.userID,
			OrgID:     l.orgID,
			CourseID:  &p.courseID,
			Reason:    "problem_solved",
			RefID:     &p.id,
			RefType:   &refType,
			XP:        xpAfterHints(rewards.XPProblemSolved, hints, p.content.HintPenaltyPct),
			DedupeKey: "cp:" + p.id,
		}).XPGained
	}
	if verdict == statusAccepted && allSolved {
		if _, _, err := s.courses.CompleteModule(ctx, l.userID, l.orgID, p.moduleID, p.courseID); err != nil {
			return SubmitResult{}, fmt.Errorf("codingpractice.submit: complete: %w", err)
		}
		out.ModuleCompleted = true
	}
	return out, nil
}

func (s *service) standing(ctx context.Context, l learner, problemID, language string, r assessment.RunResult) (*Standing, error) {
	var solvers, slower, withMemory, heavier int
	if err := s.pool.QueryRow(ctx,
		`WITH best AS (
		   SELECT MIN(runtime_ms) AS rt, MIN(memory_kb) AS mem
		     FROM coding_problem_submissions
		    WHERE problem_id = $1 AND org_id = $2 AND language = $3 AND status = $4 AND user_id <> $5
		    GROUP BY user_id
		 )
		 SELECT COUNT(*), COUNT(*) FILTER (WHERE rt > $6), COUNT(mem), COUNT(*) FILTER (WHERE mem > $7)
		   FROM best`,
		problemID, l.orgID, language, statusAccepted, l.userID, r.RuntimeMs, r.MemoryKb,
	).Scan(&solvers, &slower, &withMemory, &heavier); err != nil {
		return nil, fmt.Errorf("codingpractice.submit: standing: %w", err)
	}
	st := &Standing{Solvers: solvers, RuntimeBeatsPct: beatsPct(solvers, slower)}
	if r.MemoryKb > 0 {
		st.MemoryBeatsPct = beatsPct(withMemory, heavier)
	}
	return st, nil
}

func estimateSuccess(accepted, attempts int) *SuccessEstimate {
	if attempts == 0 {
		return nil
	}
	return &SuccessEstimate{
		Probability: float64(accepted) / float64(attempts),
		Confidence:  min(float64(attempts)/estimateFullAttempts, estimateMaxConfidence),
		Attempts:    attempts,
	}
}

func beatsPct(others, worse int) *int {
	if others < minStandingSolvers {
		return nil
	}
	pct := worse * 100 / others
	return &pct
}

func verdictOf(r assessment.RunResult) string {
	if r.Status == runStatusError {
		return statusCompileError
	}
	for _, c := range r.Cases {
		if !c.Passed {
			if c.Status == statusAccepted {
				return statusWrongAnswer
			}
			return c.Status
		}
	}
	if r.TestsTotal == 0 || r.TestsPassed != r.TestsTotal {
		return statusWrongAnswer
	}
	return statusAccepted
}

func redactHidden(r *assessment.RunResult) {
	for i := range r.Cases {
		if r.Cases[i].Hidden {
			r.Cases[i].Stdout, r.Cases[i].Stderr = "", ""
		}
	}
}

func (s *service) saveSubmission(ctx context.Context, verdict string, sub codesim.Submission, insert func(pgx.Tx) (string, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := insert(tx)
		if err != nil {
			return err
		}
		if verdict != statusAccepted {
			return nil
		}
		sub.SubmissionID = id
		return codesim.Record(ctx, tx, sub, s.similar)
	})
}
