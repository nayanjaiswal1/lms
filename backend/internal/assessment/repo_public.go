package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/pagination"
)

type PublicAttempt struct {
	ID           string  `json:"id"`
	AssessmentID string  `json:"assessment_id"`
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Phone        *string `json:"phone,omitempty"`

	SessionToken string          `json:"-"`
	Answers      json.RawMessage `json:"answers,omitempty"`
	Score        *float64        `json:"score,omitempty"`
	MaxScore     *float64        `json:"max_score,omitempty"`
	Percentage   *float64        `json:"percentage,omitempty"`
	Passed       *bool           `json:"passed,omitempty"`
	Status       string          `json:"status"`
	StartedAt    time.Time       `json:"started_at"`
	SubmittedAt  *time.Time      `json:"submitted_at,omitempty"`
	DurationSec  *int            `json:"duration_sec,omitempty"`
	CreatedAt    time.Time       `json:"-"`
}

const publicAttemptColumns = `id, assessment_id, anonymous_identity, COALESCE(active_session_token, ''),
	answers, score, max_score, percentage, passed, status, started_at, submitted_at,
	NULLIF(duration_seconds, 0), created_at`

func scanPublicAttempt(row pgx.Row) (PublicAttempt, error) {
	var att PublicAttempt
	var answers, identity []byte
	if err := row.Scan(
		&att.ID, &att.AssessmentID, &identity, &att.SessionToken,
		&answers, &att.Score, &att.MaxScore, &att.Percentage, &att.Passed,
		&att.Status, &att.StartedAt, &att.SubmittedAt, &att.DurationSec, &att.CreatedAt,
	); err != nil {
		return PublicAttempt{}, err
	}

	var who map[string]any
	if len(identity) > 0 && json.Unmarshal(identity, &who) == nil {
		att.Name, _ = who["name"].(string)
		att.Email, _ = who["email"].(string)
		if phone, ok := who["phone"].(string); ok {
			att.Phone = &phone
		}
	}
	if len(answers) > 0 {
		att.Answers = answers
	}
	return att, nil
}

func (r *Repo) GetAssessmentByShortCode(ctx context.Context, code string) (Assessment, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT a.id, a.org_id, a.title, a.slug, a.description, a.type, a.status,
		        a.parent_type, a.parent_id, a.duration_minutes, a.pass_percentage,
		        a.max_attempts, a.total_points, a.mock_mode, a.shuffle_questions, a.shuffle_options,
		        a.allow_backtrack, a.show_results, a.starts_at, a.ends_at, a.proctoring,
		        a.created_by, a.published_at, a.created_at, a.updated_at,
		        (SELECT count(*) FROM assessment_questions aq WHERE aq.assessment_id = a.id),
		        a.short_code, NULL::uuid, NULL::text, NULL::text
		 FROM assessments a
		 WHERE a.short_code = $1 AND a.status = 'published'`, code)
	return scanAssessment(row)
}

func (r *Repo) CreatePublicAttempt(ctx context.Context, assessmentID, name, email string, phone *string, maxAttempts int) (PublicAttempt, error) {
	var att PublicAttempt

	anonIdentity := map[string]interface{}{
		"name":  name,
		"email": email,
	}
	if phone != nil {
		anonIdentity["phone"] = *phone
	}
	anonJSON, _ := json.Marshal(anonIdentity)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: create public attempt: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1 || ':' || lower($2), 0))`, assessmentID, email); err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: create public attempt: lock: %w", err)
	}
	var used int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM assessment_attempts
		 WHERE assessment_id = $1 AND user_id IS NULL AND lower(anonymous_identity->>'email') = lower($2)`,
		assessmentID, email,
	).Scan(&used); err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: create public attempt: count: %w", err)
	}
	if used >= maxAttempts {
		return PublicAttempt{}, ErrNoAttemptsLeft
	}

	att.SessionToken = authtoken.RandomHex(sessionTokenBytes)
	err = tx.QueryRow(ctx,
		`INSERT INTO assessment_attempts (assessment_id, org_id, user_id, anonymous_identity, status, started_at, active_session_token)
		 SELECT id, org_id, NULL, $2, 'in_progress', now(), $3 FROM assessments WHERE id = $1
		 RETURNING id, started_at`,
		assessmentID, anonJSON, authtoken.Hash(att.SessionToken),
	).Scan(&att.ID, &att.StartedAt)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: create public attempt: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: create public attempt: commit: %w", err)
	}
	att.AssessmentID = assessmentID
	att.Name = name
	att.Email = email
	att.Phone = phone
	att.Status = "in_progress"
	return att, nil
}

func (r *Repo) GetPublicAttemptByToken(ctx context.Context, token string) (PublicAttempt, error) {
	att, err := scanPublicAttempt(r.pool.QueryRow(ctx,
		`SELECT `+publicAttemptColumns+` FROM assessment_attempts
		 WHERE active_session_token = ANY($1) AND user_id IS NULL`, storedSessionTokens(token)))
	if errors.Is(err, pgx.ErrNoRows) {
		return PublicAttempt{}, ErrNotFound
	}
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: get public attempt: %w", err)
	}
	return att, nil
}

func (r *Repo) FinalizePublicAttempt(ctx context.Context, token string, answersRaw json.RawMessage, totalScore, maxScore, pct float64, passed bool, durationSec int) (PublicAttempt, error) {
	att, err := r.GetPublicAttemptByToken(ctx, token)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment.FinalizePublicAttempt: %w", err)
	}
	if att.Status == "submitted" {
		return att, nil
	}

	_, err = r.pool.Exec(ctx,
		`UPDATE assessment_attempts
		 SET answers = $2, score = $3, max_score = $4, percentage = $5,
		     passed = $6, status = 'submitted', submitted_at = now(), duration_seconds = $7, updated_at = now()
		 WHERE active_session_token = ANY($1) AND status = 'in_progress' AND user_id IS NULL`,
		storedSessionTokens(token), answersRaw, totalScore, maxScore, pct, passed, durationSec,
	)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: submit public attempt: %w", err)
	}

	att.Score = &totalScore
	att.MaxScore = &maxScore
	att.Percentage = &pct
	att.Passed = &passed
	att.Status = "submitted"
	att.DurationSec = &durationSec
	att.Answers = answersRaw
	return att, nil
}

func (r *Repo) OverridePublicAttemptScore(ctx context.Context, orgID, publicAttemptID, reviewerID string, score float64, note string) (PublicAttempt, error) {
	var passPercent, maxScore float64
	if err := r.pool.QueryRow(ctx,
		`SELECT a.pass_percentage, aa.max_score
		 FROM assessment_attempts aa JOIN assessments a ON a.id = aa.assessment_id
		 WHERE aa.id = $1 AND a.org_id = $2 AND aa.user_id IS NULL AND aa.status = 'submitted'`,
		publicAttemptID, orgID).Scan(&passPercent, &maxScore); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PublicAttempt{}, ErrNotFound
		}
		return PublicAttempt{}, fmt.Errorf("assessment: load public attempt for override: %w", err)
	}

	var pct float64
	if maxScore > 0 {
		pct = (score / maxScore) * 100
	}
	passed := pct >= passPercent

	tag, err := r.pool.Exec(ctx,
		`UPDATE assessment_attempts
		 SET score = $2, percentage = $3, passed = $4,
		     override_note = $5, overridden_by = $6, overridden_at = now()
		 WHERE id = $1 AND user_id IS NULL`,
		publicAttemptID, score, pct, passed, note, reviewerID)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: override public attempt score: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return PublicAttempt{}, ErrNotFound
	}

	att, err := scanPublicAttempt(r.pool.QueryRow(ctx,
		`SELECT `+publicAttemptColumns+` FROM assessment_attempts WHERE id = $1 AND user_id IS NULL`, publicAttemptID))
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment: reload overridden public attempt: %w", err)
	}
	return att, nil
}

func (r *Repo) ListPublicAttempts(ctx context.Context, assessmentID string, p pagination.Params) (pagination.Page[PublicAttempt], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[PublicAttempt]{
		Select: `SELECT ` + publicAttemptColumns + ` FROM assessment_attempts
		 WHERE assessment_id = $1 AND user_id IS NULL`,
		Args:    []any{assessmentID},
		TimeCol: "created_at",
		IDCol:   "id",
		Scan:    func(row pgx.Rows) (PublicAttempt, error) { return scanPublicAttempt(row) },
		Key:     func(a PublicAttempt) (time.Time, string) { return a.CreatedAt, a.ID },
	})
	if err != nil {
		return pagination.Page[PublicAttempt]{}, fmt.Errorf("assessment: list public attempts: %w", err)
	}
	return page, nil
}
