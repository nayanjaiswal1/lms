package assessment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/codesim"
	"github.com/nayanjaiswal1/kit/pagination"
)

type AssignedAssessment struct {
	Assessment
	AttemptsUsed        int      `json:"attempts_used"`
	BestPercentage      *float64 `json:"best_percentage"`
	BestPassed          *bool    `json:"best_passed"`
	ActiveAttempt       *string  `json:"active_attempt_id"`
	EvaluatingAttemptID *string  `json:"evaluating_attempt_id"`
}

func (r *Repo) ListAssignedForUser(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[AssignedAssessment], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[AssignedAssessment]{
		Select: `SELECT a.id, a.org_id, a.title, a.slug, a.description, a.type, a.status,
		        a.parent_type, a.parent_id, a.duration_minutes, a.pass_percentage,
		        a.max_attempts, a.total_points, a.mock_mode, a.shuffle_questions, a.shuffle_options,
		        a.allow_backtrack, a.show_results, a.starts_at, a.ends_at, a.proctoring,
		        a.created_by, a.published_at, a.created_at, a.updated_at,
		        (SELECT count(*) FROM assessment_questions aq WHERE aq.assessment_id = a.id),
		        (SELECT count(*) FROM assessment_attempts at
		           WHERE at.assessment_id = a.id AND at.user_id = $2
		             AND at.status IN ('submitted','evaluating','evaluated','eval_failed','expired')),
		        (SELECT max(at.percentage) FROM assessment_attempts at
		           WHERE at.assessment_id = a.id AND at.user_id = $2
		             AND at.status IN ('evaluated')),
		        (SELECT bool_or(at.passed) FROM assessment_attempts at
		           WHERE at.assessment_id = a.id AND at.user_id = $2 AND at.status = 'evaluated'),
		        (SELECT at.id FROM assessment_attempts at
		           WHERE at.assessment_id = a.id AND at.user_id = $2
		             AND at.status IN ('created','in_progress') LIMIT 1),
		        (SELECT at.id FROM assessment_attempts at
		           WHERE at.assessment_id = a.id AND at.user_id = $2
		             AND at.status IN ('submitted','evaluating') LIMIT 1)
		 FROM assessments a
		 WHERE a.org_id = $1
		   AND a.status IN ('published','scheduled','active')
		   AND EXISTS (
		     SELECT 1 FROM content_assignments ca
		     WHERE ca.content_type = 'assessment' AND ca.content_id = a.id
		       AND ((ca.assignee_type = 'user' AND ca.assignee_id = $2)
		         OR (ca.assignee_type = 'group' AND ca.assignee_id IN
		             (SELECT group_id FROM group_members WHERE user_id = $2 AND role = 'student')))
		   )`,
		Args:    []any{orgID, userID},
		TimeCol: "a.updated_at",
		IDCol:   "a.id",
		Scan: func(row pgx.Rows) (AssignedAssessment, error) {
			var aa AssignedAssessment
			var proctoring []byte
			if err := row.Scan(&aa.ID, &aa.OrgID, &aa.Title, &aa.Slug, &aa.Description, &aa.Type, &aa.Status,
				&aa.ParentType, &aa.ParentID, &aa.DurationMinutes, &aa.PassPercentage,
				&aa.MaxAttempts, &aa.TotalPoints, &aa.MockMode, &aa.ShuffleQuestions, &aa.ShuffleOptions,
				&aa.AllowBacktrack, &aa.ShowResults, &aa.StartsAt, &aa.EndsAt, &proctoring,
				&aa.CreatedBy, &aa.PublishedAt, &aa.CreatedAt, &aa.UpdatedAt, &aa.QuestionCount,
				&aa.AttemptsUsed, &aa.BestPercentage, &aa.BestPassed, &aa.ActiveAttempt,
				&aa.EvaluatingAttemptID); err != nil {
				return aa, fmt.Errorf("assessment: scan assigned: %w", err)
			}
			p, err := decodeProctoring(aa.ParentType, string(aa.Type), proctoring)
			if err != nil {
				return aa, fmt.Errorf("assessment: %w", err)
			}
			aa.Proctoring = p
			return aa, nil
		},
		Key: func(a AssignedAssessment) (time.Time, string) { return a.UpdatedAt, a.ID },
	})
	if err != nil {
		return pagination.Page[AssignedAssessment]{}, fmt.Errorf("assessment: list assigned: %w", err)
	}
	return page, nil
}

func (r *Repo) CountFinalAttempts(ctx context.Context, assessmentID, userID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM assessment_attempts
		 WHERE assessment_id = $1 AND user_id = $2
		   AND status IN ('submitted','evaluating','evaluated','eval_failed','expired')`,
		assessmentID, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("assessment: count attempts: %w", err)
	}
	return n, nil
}

func (r *Repo) FindActiveAttempt(ctx context.Context, assessmentID, userID string) (string, bool, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`SELECT id FROM assessment_attempts
		 WHERE assessment_id = $1 AND user_id = $2 AND status IN ('created','in_progress')
		 ORDER BY created_at DESC LIMIT 1`, assessmentID, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("assessment: find active attempt: %w", err)
	}
	return id, true, nil
}

func (r *Repo) CreateAttempt(ctx context.Context, a Attempt, questions []AssessmentQuestion) (Attempt, error) {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO assessment_attempts
			   (assessment_id, user_id, org_id, attempt_number, status, started_at,
			    expires_at, snapshot)
			 VALUES ($1, $2, $3, $4, 'in_progress', $5, $6, $7)
			 RETURNING id, created_at`,
			a.AssessmentID, a.UserID, a.OrgID, a.AttemptNumber, a.StartedAt,
			a.ExpiresAt, a.Snapshot).Scan(&a.ID, &a.CreatedAt)
		if err != nil {
			return fmt.Errorf("assessment: insert attempt: %w", err)
		}
		for _, q := range questions {
			if _, err := tx.Exec(ctx,
				`INSERT INTO attempt_answers
				   (attempt_id, assessment_question_id, question_id, max_points)
				 VALUES ($1, $2, $3, $4)`,
				a.ID, q.ID, q.QuestionID, q.Points); err != nil {
				return fmt.Errorf("assessment: seed answer row: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return Attempt{}, fmt.Errorf("assessment.CreateAttempt: %w", err)
	}
	a.Status = AttemptInProgress
	return a, nil
}

func (r *Repo) GetAttempt(ctx context.Context, attemptID string) (Attempt, error) {
	var a Attempt
	err := r.pool.QueryRow(ctx,
		`SELECT id, assessment_id, user_id, org_id, attempt_number, status,
		        started_at, submitted_at, evaluated_at, expires_at, duration_seconds,
		        score, max_score, percentage, passed, auto_submitted,
		        snapshot, proctoring_summary, reward_result, created_at, active_session_token
		 FROM assessment_attempts WHERE id = $1`, attemptID,
	).Scan(&a.ID, &a.AssessmentID, &a.UserID, &a.OrgID, &a.AttemptNumber, &a.Status,
		&a.StartedAt, &a.SubmittedAt, &a.EvaluatedAt, &a.ExpiresAt, &a.DurationSeconds,
		&a.Score, &a.MaxScore, &a.Percentage, &a.Passed, &a.AutoSubmitted,
		&a.Snapshot, &a.ProctoringSummary, &a.RewardResult, &a.CreatedAt, &a.ActiveSessionToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Attempt{}, ErrNotFound
		}
		return Attempt{}, fmt.Errorf("assessment: get attempt: %w", err)
	}
	return a, nil
}

func (r *Repo) GetAssessmentTitle(ctx context.Context, assessmentID string) (string, error) {
	var title string
	err := r.pool.QueryRow(ctx, `SELECT title FROM assessments WHERE id = $1`, assessmentID).Scan(&title)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("assessment: get assessment title: %w", err)
	}
	return title, nil
}

func (r *Repo) RotateSessionToken(ctx context.Context, attemptID string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("assessment: generate session token: %w", err)
	}
	token := hex.EncodeToString(buf)
	tag, err := r.pool.Exec(ctx,
		`UPDATE assessment_attempts SET active_session_token = $2 WHERE id = $1`,
		attemptID, token)
	if err != nil {
		return "", fmt.Errorf("assessment: rotate session token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrNotFound
	}
	return token, nil
}

type ExpiredAttemptRef struct {
	ID     string
	OrgID  string
	UserID string
}

func (r *Repo) ListExpiredInProgressAttempts(ctx context.Context, limit int) ([]ExpiredAttemptRef, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, user_id FROM assessment_attempts
		 WHERE status = 'in_progress' AND expires_at IS NOT NULL AND expires_at < now()
		 LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("assessment: list expired in-progress attempts: %w", err)
	}
	defer rows.Close()

	refs := []ExpiredAttemptRef{}
	for rows.Next() {
		var ref ExpiredAttemptRef
		if err := rows.Scan(&ref.ID, &ref.OrgID, &ref.UserID); err != nil {
			return nil, fmt.Errorf("assessment: scan expired attempt: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("assessment: iterate expired attempts: %w", err)
	}
	return refs, nil
}

func (r *Repo) SetAttemptRewardResult(ctx context.Context, attemptID string, result any) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("assessment: marshal reward result: %w", err)
	}
	_, err = r.pool.Exec(ctx,
		`UPDATE assessment_attempts SET reward_result = $2 WHERE id = $1`,
		attemptID, data)
	if err != nil {
		return fmt.Errorf("assessment: set reward result: %w", err)
	}
	return nil
}

func (r *Repo) SaveAnswer(ctx context.Context, attemptID, assessmentQuestionID string, answer json.RawMessage, transcript *string, timeSpent int) error {
	answer = orEmptyJSON(answer)
	tag, err := r.pool.Exec(ctx,
		`UPDATE attempt_answers
		   SET answer                = $3,
		       transcript            = COALESCE($4, transcript),
		       time_spent_seconds    = time_spent_seconds + $5,
		       updated_at            = now()
		 WHERE attempt_id = $1 AND assessment_question_id = $2`,
		attemptID, assessmentQuestionID, answer, transcript, timeSpent)
	if err != nil {
		return fmt.Errorf("assessment: save answer: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type SavedAnswer struct {
	AssessmentQuestionID string          `json:"assessment_question_id"`
	Answer               json.RawMessage `json:"answer"`
	Transcript           *string         `json:"transcript"`
	Marked               bool            `json:"marked"`
}

type AttemptView struct {
	Attempt    Attempt
	Questions  []StudentQuestion
	Answers    []SavedAnswer
	Assessment Assessment
	Resumed    bool
}

func (r *Repo) ListSavedAnswers(ctx context.Context, attemptID string) ([]SavedAnswer, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT assessment_question_id, answer, transcript, marked_for_review
		 FROM attempt_answers
		 WHERE attempt_id = $1 AND (answer <> '{}'::jsonb OR transcript IS NOT NULL OR marked_for_review)`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("assessment: list saved answers: %w", err)
	}
	defer rows.Close()
	out := []SavedAnswer{}
	for rows.Next() {
		var a SavedAnswer
		if err := rows.Scan(&a.AssessmentQuestionID, &a.Answer, &a.Transcript, &a.Marked); err != nil {
			return nil, fmt.Errorf("assessment: scan saved answer: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repo) SaveMarks(ctx context.Context, attemptID string, marks map[string]bool) error {
	ids := make([]string, 0, len(marks))
	flags := make([]bool, 0, len(marks))
	for id, on := range marks {
		ids = append(ids, id)
		flags = append(flags, on)
	}
	_, err := r.pool.Exec(ctx,
		`UPDATE attempt_answers ans
		    SET marked_for_review = m.marked, updated_at = now()
		   FROM unnest($2::uuid[], $3::bool[]) AS m(aq_id, marked)
		  WHERE ans.attempt_id = $1 AND ans.assessment_question_id = m.aq_id`,
		attemptID, ids, flags)
	if err != nil {
		return fmt.Errorf("assessment: save marks: %w", err)
	}
	return nil
}

type AnswerRow struct {
	ID                   string
	AssessmentQuestionID string
	QuestionID           string
	Type                 string
	Title                string
	Answer               json.RawMessage
	Transcript           *string
	MaxPoints            float64
	Content              json.RawMessage
}

func (r *Repo) ListAnswersForGrading(ctx context.Context, attemptID string) ([]AnswerRow, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT ans.id, ans.assessment_question_id, ans.question_id, q.type, q.title,
		        ans.answer, ans.transcript, ans.max_points, cv.content
		 FROM attempt_answers ans
		 JOIN assessment_questions aq ON aq.id = ans.assessment_question_id
		 JOIN questions q ON q.id = ans.question_id
		 JOIN question_versions cv ON cv.id = ans.version_id
		 WHERE ans.attempt_id = $1
		 ORDER BY aq.position`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("assessment: list answers for grading: %w", err)
	}
	defer rows.Close()

	out := []AnswerRow{}
	for rows.Next() {
		var a AnswerRow
		var answer, content []byte
		if err := rows.Scan(&a.ID, &a.AssessmentQuestionID, &a.QuestionID, &a.Type, &a.Title,
			&answer, &a.Transcript, &a.MaxPoints, &content); err != nil {
			return nil, fmt.Errorf("assessment: scan answer row: %w", err)
		}
		a.Answer = answer
		a.Content = content
		out = append(out, a)
	}
	return out, rows.Err()
}

type AttemptQuestionContent struct {
	Type    string
	Content json.RawMessage
}

func (r *Repo) GetAttemptQuestionContent(ctx context.Context, attemptID, assessmentQuestionID string) (AttemptQuestionContent, error) {
	var out AttemptQuestionContent
	var content []byte
	err := r.pool.QueryRow(ctx,
		`SELECT q.type, cv.content
		 FROM attempt_answers ans
		 JOIN assessment_questions aq ON aq.id = ans.assessment_question_id
		 JOIN questions q ON q.id = ans.question_id
		 JOIN question_versions cv ON cv.id = ans.version_id
		 WHERE ans.attempt_id = $1 AND ans.assessment_question_id = $2`,
		attemptID, assessmentQuestionID).Scan(&out.Type, &content)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AttemptQuestionContent{}, ErrNotFound
		}
		return AttemptQuestionContent{}, fmt.Errorf("assessment: get attempt question content: %w", err)
	}
	out.Content = content
	return out, nil
}

type GradedAnswer struct {
	AnswerID      string
	IsCorrect     bool
	PointsAwarded float64
}

func (r *Repo) FinalizeAttempt(ctx context.Context, attemptID, status string, score, maxScore, percentage float64, passed, autoSubmitted bool, durationSeconds int, summary json.RawMessage, graded []GradedAnswer) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		if len(graded) > 0 {
			answerIDs := make([]string, len(graded))
			isCorrects := make([]bool, len(graded))
			pointsAwarded := make([]float64, len(graded))
			for i, g := range graded {
				answerIDs[i] = g.AnswerID
				isCorrects[i] = g.IsCorrect
				pointsAwarded[i] = g.PointsAwarded
			}
			if _, err := tx.Exec(ctx,
				`UPDATE attempt_answers ans
				 SET is_correct     = u.is_correct,
				     points_awarded = u.points_awarded,
				     evaluated_at   = now()
				 FROM unnest($1::uuid[], $2::boolean[], $3::numeric[])
				      AS u(id, is_correct, points_awarded)
				 WHERE ans.id = u.id`,
				answerIDs, isCorrects, pointsAwarded); err != nil {
				return fmt.Errorf("assessment: write graded answers: %w", err)
			}
		}
		tag, err := tx.Exec(ctx,
			`UPDATE assessment_attempts
			   SET status = $2, score = $3, max_score = $4, percentage = $5,
			       passed = $6, auto_submitted = $7, duration_seconds = $8,
			       submitted_at = COALESCE(submitted_at, now()),
			       evaluated_at = CASE WHEN $2 = 'evaluated' THEN now() ELSE evaluated_at END,
			       proctoring_summary = $9, updated_at = now()
			 WHERE id = $1 AND status IN ('created','in_progress','submitted','evaluating')`,
			attemptID, status, score, maxScore, percentage, passed, autoSubmitted,
			durationSeconds, summary)
		if err != nil {
			return fmt.Errorf("assessment: finalize attempt: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrConflict
		}
		return nil
	})
}

func (r *Repo) OverrideAnswerScore(ctx context.Context, orgID, attemptID, answerID, reviewerID string, score float64, note string) (Attempt, error) {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE attempt_answers ans
			 SET points_awarded = $3,
			     is_correct      = ($3 >= ans.max_points AND ans.max_points > 0),
			     evaluated_at    = now(),
			     override_note   = $4,
			     overridden_by   = $5,
			     overridden_at   = now()
			 FROM assessment_attempts att
			 WHERE ans.id = $2 AND ans.attempt_id = $1
			   AND att.id = ans.attempt_id AND att.org_id = $6`,
			attemptID, answerID, score, note, reviewerID, orgID)
		if err != nil {
			return fmt.Errorf("assessment: override answer score: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}

		tag, err = tx.Exec(ctx,
			`UPDATE assessment_attempts a
			 SET score      = s.total,
			     percentage = CASE WHEN a.max_score > 0 THEN 100 * s.total / a.max_score ELSE 0 END,
			     passed     = CASE WHEN a.max_score > 0 THEN (100 * s.total / a.max_score) >= asmt.pass_percentage ELSE false END,
			     updated_at = now()
			 FROM (SELECT sum(points_awarded) AS total FROM attempt_answers WHERE attempt_id = $1) s,
			      assessments asmt
			 WHERE a.id = $1 AND asmt.id = a.assessment_id`,
			attemptID)
		if err != nil {
			return fmt.Errorf("assessment: recompute attempt totals after override: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return Attempt{}, fmt.Errorf("assessment.OverrideAnswerScore: %w", err)
	}
	return r.GetAttempt(ctx, attemptID)
}

func (r *Repo) RecordCodingSubmission(ctx context.Context, answerID, language, source string, res RunResult, similar *codesim.Submission, threshold float64) error {
	resultJSON, err := json.Marshal(res.Cases)
	if err != nil {
		return fmt.Errorf("assessment: marshal coding result: %w", err)
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx,
			`INSERT INTO coding_submissions
			   (attempt_answer_id, language, source_code, status, tests_total, tests_passed,
			    runtime_ms, memory_kb, compile_output, result, evaluated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10, now()) RETURNING id`,
			answerID, language, source, res.Status, res.TestsTotal, res.TestsPassed,
			res.RuntimeMs, res.MemoryKb, res.CompileOutput, resultJSON).Scan(&id); err != nil {
			return err
		}
		if similar == nil {
			return nil
		}
		sub := *similar
		sub.SubmissionID = id
		return codesim.Record(ctx, tx, sub, threshold)
	})
	if err != nil {
		return fmt.Errorf("assessment: record coding submission: %w", err)
	}
	return nil
}

type ReviewItem struct {
	AssessmentQuestionID string          `json:"assessment_question_id"`
	QuestionID           string          `json:"question_id"`
	Title                string          `json:"title"`
	Type                 string          `json:"type"`
	Position             int             `json:"position"`
	MaxPoints            float64         `json:"max_points"`
	PointsAwarded        float64         `json:"points_awarded"`
	IsCorrect            *bool           `json:"is_correct"`
	Answer               json.RawMessage `json:"answer"`
	CorrectAnswer        json.RawMessage `json:"correct_answer,omitempty"`
	Explanation          string          `json:"explanation,omitempty"`
	Coding               json.RawMessage `json:"coding_result,omitempty"`
	Options              []ReviewOption  `json:"options,omitempty"`
	Prompt               string          `json:"prompt,omitempty"`
}

type ReviewOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (r *Repo) AttemptReview(ctx context.Context, attemptID string) ([]ReviewItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT aq.id, q.id, q.title, q.type, aq.position, ans.max_points, ans.points_awarded,
		        ans.is_correct, ans.answer, cv.content, ans.id
		 FROM attempt_answers ans
		 JOIN assessment_questions aq ON aq.id = ans.assessment_question_id
		 JOIN questions q ON q.id = ans.question_id
		 JOIN question_versions cv ON cv.id = ans.version_id
		 WHERE ans.attempt_id = $1
		 ORDER BY aq.position`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("assessment: attempt review: %w", err)
	}
	defer rows.Close()

	out := []ReviewItem{}
	answerIDs := []string{}
	for rows.Next() {
		var it ReviewItem
		var answer, content []byte
		var answerID string
		if err := rows.Scan(&it.AssessmentQuestionID, &it.QuestionID, &it.Title, &it.Type, &it.Position, &it.MaxPoints,
			&it.PointsAwarded, &it.IsCorrect, &answer, &content, &answerID); err != nil {
			return nil, fmt.Errorf("assessment: scan review: %w", err)
		}
		it.Answer = answer

		switch it.Type {
		case QuestionTypeMCQ:
			var c MCQContent
			if err := json.Unmarshal(content, &c); err == nil {
				correct := []string{}
				for _, o := range c.Options {
					it.Options = append(it.Options, ReviewOption{ID: o.ID, Text: o.Text})
					if o.IsCorrect {
						correct = append(correct, o.ID)
					}
				}
				if ca, err := json.Marshal(map[string]any{"selected": correct}); err == nil {
					it.CorrectAnswer = ca
				}
				it.Explanation = c.Explanation
				it.Prompt = c.Prompt
			}
		default:
			reviewObjective(&it, content)
		}
		out = append(out, it)
		answerIDs = append(answerIDs, answerID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("assessment.AttemptReview: %w", err)
	}

	if len(answerIDs) == 0 {
		return out, nil
	}

	codingRows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (attempt_answer_id)
		        attempt_answer_id, status, tests_passed, tests_total
		 FROM coding_submissions
		 WHERE attempt_answer_id = ANY($1)
		 ORDER BY attempt_answer_id, created_at DESC`, answerIDs)
	if err != nil {
		return nil, fmt.Errorf("assessment: load coding summaries: %w", err)
	}
	defer codingRows.Close()

	codingByAnswerID := make(map[string]json.RawMessage, len(answerIDs))
	for codingRows.Next() {
		var answerID, status string
		var passed, total int
		if err := codingRows.Scan(&answerID, &status, &passed, &total); err != nil {
			return nil, fmt.Errorf("assessment: scan coding summary: %w", err)
		}
		summary, _ := json.Marshal(map[string]any{
			"status": status, "tests_passed": passed, "tests_total": total,
		})
		codingByAnswerID[answerID] = summary
	}
	if err := codingRows.Err(); err != nil {
		return nil, fmt.Errorf("assessment: coding summaries rows: %w", err)
	}

	for i, answerID := range answerIDs {
		if out[i].Type != QuestionTypeCoding {
			continue
		}
		if summary, ok := codingByAnswerID[answerID]; ok {
			out[i].Coding = summary
		}
	}

	return out, nil
}

func orEmptyJSON(b json.RawMessage) json.RawMessage {
	if len(b) == 0 {
		return json.RawMessage(`{}`)
	}
	return b
}

func (r *Repo) InsertEvent(ctx context.Context, attemptID, userID, eventType, severity string, metadata json.RawMessage, clientTS *time.Time) error {
	metadata = orEmptyJSON(metadata)
	_, err := r.pool.Exec(ctx,
		`INSERT INTO attempt_events (attempt_id, user_id, event_type, severity, metadata, client_ts)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		attemptID, userID, eventType, severity, metadata, clientTS)
	if err != nil {
		return fmt.Errorf("assessment: insert event: %w", err)
	}
	return nil
}

type EventTally map[string]int

func (r *Repo) TallyEvents(ctx context.Context, attemptID string) (EventTally, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT event_type, count(*) FROM attempt_events
		 WHERE attempt_id = $1 GROUP BY event_type`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("assessment: tally events: %w", err)
	}
	defer rows.Close()

	tally := EventTally{}
	for rows.Next() {
		var t string
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			return nil, fmt.Errorf("assessment: scan tally: %w", err)
		}
		tally[t] = n
	}
	return tally, rows.Err()
}

type ProctoringEvent struct {
	EventType string          `json:"event_type"`
	Severity  string          `json:"severity"`
	Metadata  json.RawMessage `json:"metadata"`
	CreatedAt time.Time       `json:"created_at"`
}

func (r *Repo) ListEvents(ctx context.Context, attemptID string) ([]ProctoringEvent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT event_type, severity, metadata, created_at
		 FROM attempt_events WHERE attempt_id = $1 ORDER BY created_at`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("assessment: list events: %w", err)
	}
	defer rows.Close()

	out := []ProctoringEvent{}
	for rows.Next() {
		var e ProctoringEvent
		var meta []byte
		if err := rows.Scan(&e.EventType, &e.Severity, &meta, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("assessment: scan event: %w", err)
		}
		e.Metadata = meta
		out = append(out, e)
	}
	return out, rows.Err()
}
