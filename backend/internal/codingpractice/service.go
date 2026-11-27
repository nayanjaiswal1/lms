// Package codingpractice serves LeetCode-style practice modules
// (course_modules.type = "coding"): a problem list, sample runs and unlimited
// graded submissions. It is not an assessment: no attempts and no timer.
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

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
)

const (
	statusAccepted     = "accepted"
	statusWrongAnswer  = "wrong_answer"
	statusCompileError = "compile_error"
	// runStatusError is what the executor reports for a run that never reached
	// the test cases (a compile error).
	runStatusError = "error"

	historyLimit = 20
	// listLimit matches the content pipeline's cap on problems per module.
	listLimit = 100
)

var (
	errProblemNotFound = errors.New("codingpractice: problem not found")
	errBadLanguage     = errors.New("codingpractice: language not offered for this problem")
)

// LastSubmission lets the editor restore the code the learner last submitted.
type LastSubmission struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// Problem is the learner view: hidden test cases are never part of Content.
type Problem struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Difficulty     string          `json:"difficulty"`
	Content        map[string]any  `json:"content"`
	Solved         bool            `json:"solved"`
	Bookmarked     bool            `json:"bookmarked"`
	LastSubmission *LastSubmission `json:"last_submission"`
}

// Submission is one row of a learner's history for a problem.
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

// SubmitResult is the outcome of grading against every test case.
type SubmitResult struct {
	Result          assessment.RunResult `json:"result"`
	Verdict         string               `json:"verdict"`
	Solved          bool                 `json:"solved"`
	ModuleCompleted bool                 `json:"module_completed"`
}

type learner struct{ orgID, userID string }

type problemRow struct {
	id, moduleID, courseID string
	content                assessment.CodingContent
}

type service struct {
	pool    *pgxpool.Pool
	courses *courses.Service
	exec    assessment.CodeExecutor
	timeout time.Duration
}

func newService(pool *pgxpool.Pool, coursesSvc *courses.Service, cfg *config.Config) *service {
	return &service{pool: pool, courses: coursesSvc, exec: assessment.NewExecutor(cfg), timeout: cfg.Judge0Timeout}
}

func (s *service) list(ctx context.Context, l learner, moduleID string) ([]Problem, error) {
	if _, err := uuid.Parse(moduleID); err != nil {
		return nil, courses.ErrNotFound
	}
	if _, err := s.courses.CheckModuleAccess(ctx, l.orgID, l.userID, moduleID); err != nil {
		return nil, fmt.Errorf("codingpractice.list: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT p.id, p.title, p.difficulty, p.content,
		        EXISTS (SELECT 1 FROM coding_problem_submissions a
		                WHERE a.problem_id = p.id AND a.user_id = $2 AND a.org_id = $3 AND a.status = $4),
		        last.language, last.source_code,
		        EXISTS (SELECT 1 FROM coding_problem_bookmarks b
		                WHERE b.problem_id = p.id AND b.user_id = $2 AND b.org_id = $3)
		 FROM coding_problems p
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
		if err := rows.Scan(&p.ID, &p.Title, &p.Difficulty, &raw, &p.Solved, &language, &code, &p.Bookmarked); err != nil {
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
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("codingpractice.list: rows: %w", err)
	}
	return out, nil
}

// problem loads a live problem and enforces the lesson gate, which is also the
// tenant scope: CheckModuleAccess only finds modules of the caller's org.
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
		// The learner only sees "not available", so the cause is logged here.
		slog.Error("codingpractice: code engine", "error", err)
		return assessment.RunResult{}, fmt.Errorf("codingpractice.execute: %w: %w", assessment.ErrExecutorUnavailable, err)
	}
	return result, nil
}

// run executes the sample cases only; nothing is saved.
func (s *service) run(ctx context.Context, l learner, problemID, language, code string) (assessment.RunResult, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return assessment.RunResult{}, err
	}
	if !slices.Contains(p.content.Languages, language) {
		return assessment.RunResult{}, errBadLanguage
	}
	return s.execute(ctx, language, code, p.content.SampleOnly())
}

// submit grades every case, saves the submission and completes the lesson once
// every live problem in it has an accepted submission.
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
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO coding_problem_submissions
		   (org_id, user_id, problem_id, language, source_code, status, tests_passed, tests_total, runtime_ms)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		l.orgID, l.userID, p.id, language, code, verdict, result.TestsPassed, result.TestsTotal, result.RuntimeMs,
	); err != nil {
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
	if verdict == statusAccepted && allSolved {
		if _, _, err := s.courses.CompleteModule(ctx, l.userID, l.orgID, p.moduleID, p.courseID); err != nil {
			return SubmitResult{}, fmt.Errorf("codingpractice.submit: complete: %w", err)
		}
		out.ModuleCompleted = true
	}
	return out, nil
}

// verdictOf is accepted when every case passes, else the first failing case's status.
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

// redactHidden drops hidden-case output: a program can echo its stdin, so the
// output would leak the hidden input.
func redactHidden(r *assessment.RunResult) {
	for i := range r.Cases {
		if r.Cases[i].Hidden {
			r.Cases[i].Stdout, r.Cases[i].Stderr = "", ""
		}
	}
}
