package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("practice: not found")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("practice: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("practice: commit tx: %w", err)
	}
	return nil
}

func (r *Repo) CreateSession(ctx context.Context, s PracticeSession) (PracticeSession, error) {
	var assessmentID, attemptID string
	var createdAt time.Time

	err := r.tx(ctx, func(tx pgx.Tx) error {
		title := s.Technology + practiceTitleSuffix
		if err := tx.QueryRow(ctx,
			`INSERT INTO assessments (org_id, title, slug, type, parent_type, status, duration_minutes,
			   pass_percentage, max_attempts, shuffle_questions, shuffle_options, allow_backtrack,
			   show_results, created_by)
			 VALUES ($1, $2, $3 || '-' || gen_random_uuid()::text, 'practice', 'standalone', 'active', 1,
			   0, 1, false, false, false, false, $4)
			 RETURNING id, created_at`,
			s.OrgID, title, strings.ToLower(strings.ReplaceAll(title, " ", "-")), s.UserID,
		).Scan(&assessmentID, &createdAt); err != nil {
			return fmt.Errorf("practice: create assessment: %w", err)
		}

		if err := tx.QueryRow(ctx,
			`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status, started_at)
			 VALUES ($1, $2, $3, 1, 'in_progress', now())
			 RETURNING id`,
			assessmentID, s.UserID, s.OrgID,
		).Scan(&attemptID); err != nil {
			return fmt.Errorf("practice: create attempt: %w", err)
		}
		return nil
	})
	if err != nil {
		return PracticeSession{}, err
	}

	s.ID = attemptID
	s.Status = StatusActive
	s.CreatedAt = createdAt
	return s, nil
}

func (r *Repo) GetSession(ctx context.Context, sessionID, userID string) (PracticeSession, error) {
	var s PracticeSession
	var title, attemptStatus string

	err := r.pool.QueryRow(ctx,
		`SELECT at.id, at.user_id, at.org_id, a.title, at.status, a.created_at, at.submitted_at,
		        (SELECT count(*) FROM attempt_answers WHERE attempt_id = at.id)
		 FROM assessment_attempts at
		 JOIN assessments a ON a.id = at.assessment_id
		 WHERE at.id = $1 AND at.user_id = $2 AND a.type = 'practice'`,
		sessionID, userID,
	).Scan(&s.ID, &s.UserID, &s.OrgID, &title, &attemptStatus, &s.CreatedAt, &s.CompletedAt, &s.QuestionCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PracticeSession{}, ErrNotFound
		}
		return PracticeSession{}, fmt.Errorf("practice: get session: %w", err)
	}

	s.Technology = strings.TrimSuffix(title, practiceTitleSuffix)
	s.Status = sessionStatusFromAttempt(attemptStatus)
	s.Difficulty = "intermediate"
	s.Category = CategoryTechnical

	items, err := r.GetItems(ctx, sessionID)
	if err != nil {
		return PracticeSession{}, err
	}
	s.Items = items
	return s, nil
}

func (r *Repo) UpdateSessionStatus(ctx context.Context, sessionID, userID string, status SessionStatus) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE assessment_attempts
		 SET status = $1, submitted_at = CASE WHEN $2 THEN now() ELSE submitted_at END
		 WHERE id = $3 AND user_id = $4`,
		attemptStatusFor(status), status == StatusCompleted, sessionID, userID)
	if err != nil {
		return fmt.Errorf("practice: update session status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const insertItemSQL = `
WITH q AS (
	INSERT INTO questions (org_id, type, title, created_by)
	VALUES ($1, 'interview_prep', left($3, 500), $2)
	RETURNING id
), v AS (
	INSERT INTO question_versions (question_id, version, content, created_by)
	SELECT id, 1, $4::jsonb, $2 FROM q
	RETURNING id, question_id
), aq AS (
	INSERT INTO assessment_questions (assessment_id, question_id, version_id, position)
	SELECT $5, v.question_id, v.id, $7 FROM v
	RETURNING id, question_id, created_at
)
INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, answer)
SELECT $6, aq.id, aq.question_id, $4::jsonb FROM aq
RETURNING id`

func (r *Repo) InsertItems(ctx context.Context, sessionID string, questions []Question) ([]PracticeItem, error) {
	if len(questions) == 0 {
		return []PracticeItem{}, nil
	}

	out := make([]PracticeItem, 0, len(questions))
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var orgID, userID, assessmentID string
		var createdAt time.Time
		if err := tx.QueryRow(ctx,
			`SELECT at.org_id, at.user_id, at.assessment_id, now()
			 FROM assessment_attempts at WHERE at.id = $1`, sessionID,
		).Scan(&orgID, &userID, &assessmentID, &createdAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("practice: load attempt for items: %w", err)
		}

		batch := &pgx.Batch{}
		for i, q := range questions {
			answerJSON, err := json.Marshal(q)
			if err != nil {
				return fmt.Errorf("practice: marshal question: %w", err)
			}
			batch.Queue(insertItemSQL, orgID, userID, q.Text, answerJSON, assessmentID, sessionID, i)
		}
		results := tx.SendBatch(ctx, batch)
		defer results.Close()
		for i, q := range questions {
			item := PracticeItem{SessionID: sessionID, Position: i, QuestionText: q.Text, tag: q, CreatedAt: createdAt}
			if err := results.QueryRow().Scan(&item.ID); err != nil {
				return fmt.Errorf("practice: insert item %d: %w", i, err)
			}
			out = append(out, item)
		}
		return results.Close()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

const (
	itemColumns = `aa.id, aa.attempt_id, aq.position, aa.answer, aa.ai_feedback, aq.created_at`
	itemFrom    = `attempt_answers aa JOIN assessment_questions aq ON aq.id = aa.assessment_question_id`
)

func (it *PracticeItem) hydrate(answerJSON []byte) {
	var ans struct {
		Question
		UserAnswer *string `json:"user_answer"`
	}
	if len(answerJSON) > 0 && json.Unmarshal(answerJSON, &ans) == nil {
		it.QuestionText = ans.Text
		it.UserAnswer = ans.UserAnswer
		it.tag = ans.Question
	}
	if it.rawFeedback != nil {
		var fb AIFeedback
		if json.Unmarshal(it.rawFeedback, &fb) == nil {
			it.AIFeedback = &fb
		}
	}
}

func scanItem(row pgx.Row) (PracticeItem, error) {
	var item PracticeItem
	var answerJSON []byte
	if err := row.Scan(&item.ID, &item.SessionID, &item.Position, &answerJSON, &item.rawFeedback, &item.CreatedAt); err != nil {
		return PracticeItem{}, err
	}
	item.hydrate(answerJSON)
	return item, nil
}

func (r *Repo) GetItems(ctx context.Context, sessionID string) ([]PracticeItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+itemColumns+` FROM `+itemFrom+` WHERE aa.attempt_id = $1 ORDER BY aq.position`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("practice: get items: %w", err)
	}
	defer rows.Close()
	out := []PracticeItem{}
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("practice: scan item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repo) SaveAnswer(ctx context.Context, sessionID, userID string, position int, answer string) (PracticeItem, error) {
	item, err := scanItem(r.pool.QueryRow(ctx,
		`UPDATE attempt_answers aa
		 SET answer = jsonb_set(COALESCE(aa.answer, '{}'::jsonb), '{user_answer}', to_jsonb($1::text)),
		     updated_at = now()
		 FROM assessment_questions aq, assessment_attempts at
		 WHERE aa.attempt_id = $2 AND aq.id = aa.assessment_question_id AND aq.position = $3
		   AND at.id = aa.attempt_id AND at.user_id = $4
		 RETURNING `+itemColumns,
		answer, sessionID, position, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PracticeItem{}, ErrNotFound
		}
		return PracticeItem{}, fmt.Errorf("practice: save answer: %w", err)
	}
	return item, nil
}

func (r *Repo) SaveFeedback(ctx context.Context, itemID string, feedback AIFeedback) (PracticeItem, error) {
	raw, err := json.Marshal(feedback)
	if err != nil {
		return PracticeItem{}, fmt.Errorf("practice: marshal feedback: %w", err)
	}
	item, err := scanItem(r.pool.QueryRow(ctx,
		`UPDATE attempt_answers aa SET ai_feedback = $1, evaluated_at = now(), updated_at = now()
		 FROM assessment_questions aq
		 WHERE aa.id = $2 AND aq.id = aa.assessment_question_id
		 RETURNING `+itemColumns,
		raw, itemID))
	if err != nil {
		return PracticeItem{}, fmt.Errorf("practice: save feedback: %w", err)
	}
	return item, nil
}

func (r *Repo) GetItemByPosition(ctx context.Context, sessionID, userID string, position int) (PracticeItem, error) {
	item, err := scanItem(r.pool.QueryRow(ctx,
		`SELECT `+itemColumns+` FROM `+itemFrom+`
		 JOIN assessment_attempts at ON at.id = aa.attempt_id
		 WHERE aa.attempt_id = $1 AND aq.position = $2 AND at.user_id = $3`,
		sessionID, position, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PracticeItem{}, ErrNotFound
		}
		return PracticeItem{}, fmt.Errorf("practice: get item: %w", err)
	}
	return item, nil
}

const (
	practiceTitleSuffix = " practice"
)

func attemptStatusFor(status SessionStatus) string {
	switch status {
	case StatusCompleted:
		return "evaluated"
	case StatusAbandoned:
		return "expired"
	default:
		return "in_progress"
	}
}

func sessionStatusFromAttempt(status string) SessionStatus {
	switch status {
	case "evaluated":
		return StatusCompleted
	case "expired":
		return StatusAbandoned
	default:
		return StatusActive
	}
}
