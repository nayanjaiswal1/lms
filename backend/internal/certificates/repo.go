package certificates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("certificates: not found")
	ErrAlreadyCertified = errors.New("certificates: certificate already issued for this course")
	ErrAlreadyRevoked   = errors.New("certificates: certificate already revoked")
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// ─── Final tests ──────────────────────────────────────────────────────────────

func (r *Repo) GetFinalTestByCourse(ctx context.Context, courseID string) (FinalTest, error) {
	var ft FinalTest
	var raw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, course_id, questions, time_limit_minutes, passing_score_percent, max_attempts, created_at, updated_at
		 FROM final_tests WHERE course_id = $1`, courseID,
	).Scan(&ft.ID, &ft.CourseID, &raw, &ft.TimeLimitMinutes, &ft.PassingScorePercent, &ft.MaxAttempts, &ft.CreatedAt, &ft.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FinalTest{}, ErrNotFound
		}
		return FinalTest{}, fmt.Errorf("certificates: get final test: %w", err)
	}
	if err := json.Unmarshal(raw, &ft.Questions); err != nil {
		return FinalTest{}, fmt.Errorf("certificates: unmarshal questions: %w", err)
	}
	return ft, nil
}

// UpsertFinalTest creates or replaces the one final test a course may have.
func (r *Repo) UpsertFinalTest(ctx context.Context, courseID, orgID string, req UpsertFinalTestRequest) (FinalTest, error) {
	raw, err := json.Marshal(req.Questions)
	if err != nil {
		return FinalTest{}, fmt.Errorf("certificates: marshal questions: %w", err)
	}
	var ft FinalTest
	var rawOut []byte
	err = r.pool.QueryRow(ctx,
		`INSERT INTO final_tests (course_id, org_id, questions, time_limit_minutes, passing_score_percent, max_attempts)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (course_id) DO UPDATE
		   SET questions = EXCLUDED.questions,
		       time_limit_minutes = EXCLUDED.time_limit_minutes,
		       passing_score_percent = EXCLUDED.passing_score_percent,
		       max_attempts = EXCLUDED.max_attempts,
		       updated_at = now()
		 RETURNING id, course_id, questions, time_limit_minutes, passing_score_percent, max_attempts, created_at, updated_at`,
		courseID, orgID, raw, req.TimeLimitMinutes, req.PassingScorePercent, req.MaxAttempts,
	).Scan(&ft.ID, &ft.CourseID, &rawOut, &ft.TimeLimitMinutes, &ft.PassingScorePercent, &ft.MaxAttempts, &ft.CreatedAt, &ft.UpdatedAt)
	if err != nil {
		return FinalTest{}, fmt.Errorf("certificates: upsert final test: %w", err)
	}
	if err := json.Unmarshal(rawOut, &ft.Questions); err != nil {
		return FinalTest{}, fmt.Errorf("certificates: unmarshal questions: %w", err)
	}
	return ft, nil
}

// ─── Attempts ─────────────────────────────────────────────────────────────────

func (r *Repo) CountAttempts(ctx context.Context, userID, assessmentID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND assessment_id = $2`,
		userID, assessmentID,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("certificates: count attempts: %w", err)
	}
	return n, nil
}

func (r *Repo) HasPassedAttempt(ctx context.Context, userID, assessmentID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM assessment_attempts WHERE user_id = $1 AND assessment_id = $2 AND passed = true)`,
		userID, assessmentID,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("certificates: has passed attempt: %w", err)
	}
	return ok, nil
}

// CreateAttemptCapped counts the learner's attempts and inserts the new one in
// a single transaction that holds a row lock on the final test, so concurrent
// submissions serialize and cannot exceed maxAttempts. Returns
// ErrAttemptsExhausted when the cap is already reached.
func (r *Repo) CreateAttemptCapped(ctx context.Context, userID, assessmentID string, maxAttempts int, answers json.RawMessage, score, total int, passed bool) (Attempt, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Attempt{}, fmt.Errorf("certificates: begin attempt tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var lockedID string
	if err := tx.QueryRow(ctx, `SELECT id FROM final_tests WHERE id = $1 FOR UPDATE`, assessmentID).Scan(&lockedID); err != nil {
		return Attempt{}, fmt.Errorf("certificates: lock final test: %w", err)
	}
	var used int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND assessment_id = $2`,
		userID, assessmentID,
	).Scan(&used); err != nil {
		return Attempt{}, fmt.Errorf("certificates: count attempts: %w", err)
	}
	if used >= maxAttempts {
		return Attempt{}, ErrAttemptsExhausted
	}

	var a Attempt
	err = tx.QueryRow(ctx,
		`INSERT INTO assessment_attempts (user_id, assessment_id, answers, score, total, passed)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, user_id, assessment_id, answers, score, total, passed, completed_at`,
		userID, assessmentID, answers, score, total, passed,
	).Scan(&a.ID, &a.UserID, &a.AssessmentID, &a.Answers, &a.Score, &a.Total, &a.Passed, &a.CompletedAt)
	if err != nil {
		return Attempt{}, fmt.Errorf("certificates: create attempt: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Attempt{}, fmt.Errorf("certificates: commit attempt: %w", err)
	}
	return a, nil
}

// ─── Certificates ─────────────────────────────────────────────────────────────

// GetCertificateForCourse returns the learner's existing certificate for a
// course, if one was already issued (a passed learner may retake nothing —
// this is the idempotency check before issuing a second one).
func (r *Repo) GetCertificateForCourse(ctx context.Context, userID, courseID string) (Certificate, error) {
	var c Certificate
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, course_id, assessment_attempt_id, issued_at, cert_uuid, issue_type, issued_by
		 FROM certificates WHERE user_id = $1 AND course_id = $2`,
		userID, courseID,
	).Scan(&c.ID, &c.UserID, &c.CourseID, &c.AssessmentAttemptID, &c.IssuedAt, &c.CertUUID, &c.IssueType, &c.IssuedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Certificate{}, ErrNotFound
		}
		return Certificate{}, fmt.Errorf("certificates: get certificate: %w", err)
	}
	return c, nil
}

// IssueCertificate inserts a new certificate row, or returns the learner's
// existing one if a concurrent caller already issued it (the partial unique
// index uq_certificates_user_course makes this race-free). attemptID is set
// only for the final-test path (nil for manual/threshold); issuedBy is set
// only for the manual path (nil otherwise).
func (r *Repo) IssueCertificate(ctx context.Context, userID, courseID string, attemptID, issuedBy *string, issueType string) (Certificate, error) {
	var c Certificate
	err := r.pool.QueryRow(ctx,
		`INSERT INTO certificates (user_id, course_id, assessment_attempt_id, issue_type, issued_by)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, course_id) WHERE course_id IS NOT NULL DO NOTHING
		 RETURNING id, user_id, course_id, assessment_attempt_id, issued_at, cert_uuid, issue_type, issued_by`,
		userID, courseID, attemptID, issueType, issuedBy,
	).Scan(&c.ID, &c.UserID, &c.CourseID, &c.AssessmentAttemptID, &c.IssuedAt, &c.CertUUID, &c.IssueType, &c.IssuedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.GetCertificateForCourse(ctx, userID, courseID)
	}
	if err != nil {
		return Certificate{}, fmt.Errorf("certificates: issue certificate: %w", err)
	}
	return c, nil
}

// GetCertificateForProject returns the member's existing project-completion
// certificate for projectID, if one was already issued — the idempotency
// check IssueProjectCompletion runs before inserting a second one. Additive
// sibling of GetCertificateForCourse; never touches course_id.
func (r *Repo) GetCertificateForProject(ctx context.Context, userID, projectID string) (Certificate, error) {
	var c Certificate
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, project_id, issued_at, cert_uuid, issue_type, issued_by, note
		 FROM certificates WHERE user_id = $1 AND project_id = $2`,
		userID, projectID,
	).Scan(&c.ID, &c.UserID, &c.ProjectID, &c.IssuedAt, &c.CertUUID, &c.IssueType, &c.IssuedBy, &c.Note)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Certificate{}, ErrNotFound
		}
		return Certificate{}, fmt.Errorf("certificates: get project certificate: %w", err)
	}
	return c, nil
}

// IssueProjectCertificate inserts a project-completion certificate row —
// additive sibling of IssueCertificate for Project Workspace
// (contract-phase5.md 5b); never writes course_id.
func (r *Repo) IssueProjectCertificate(ctx context.Context, userID, projectID string, issuedBy, note *string) (Certificate, error) {
	var c Certificate
	err := r.pool.QueryRow(ctx,
		`INSERT INTO certificates (user_id, project_id, issue_type, issued_by, note)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, user_id, project_id, issued_at, cert_uuid, issue_type, issued_by, note`,
		userID, projectID, IssueTypeProjectCompletion, issuedBy, note,
	).Scan(&c.ID, &c.UserID, &c.ProjectID, &c.IssuedAt, &c.CertUUID, &c.IssueType, &c.IssuedBy, &c.Note)
	if err != nil {
		return Certificate{}, fmt.Errorf("certificates: issue project certificate: %w", err)
	}
	return c, nil
}

func (r *Repo) ListMyCertificates(ctx context.Context, userID string) ([]CertificateView, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cert.id, cert.user_id, cert.course_id, cert.assessment_attempt_id, cert.issued_at, cert.cert_uuid,
		        cert.issue_type, cert.issued_by, c.title, u.name
		 FROM certificates cert
		 JOIN courses c ON c.id = cert.course_id
		 JOIN users u ON u.id = cert.user_id
		 WHERE cert.user_id = $1 AND cert.revoked_at IS NULL
		 ORDER BY cert.issued_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("certificates: list my certificates: %w", err)
	}
	defer rows.Close()

	out := []CertificateView{}
	for rows.Next() {
		var v CertificateView
		if err := rows.Scan(&v.ID, &v.UserID, &v.CourseID, &v.AssessmentAttemptID, &v.IssuedAt, &v.CertUUID,
			&v.IssueType, &v.IssuedBy, &v.CourseTitle, &v.LearnerName); err != nil {
			return nil, fmt.Errorf("certificates: scan certificate view: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// GetByUUID is the public, no-auth verification lookup.
func (r *Repo) GetByUUID(ctx context.Context, certUUID string) (CertificateView, error) {
	var v CertificateView
	err := r.pool.QueryRow(ctx,
		`SELECT cert.id, cert.user_id, cert.course_id, cert.assessment_attempt_id, cert.issued_at, cert.cert_uuid,
		        cert.issue_type, cert.issued_by, c.title, u.name, cert.revoked_at
		 FROM certificates cert
		 JOIN courses c ON c.id = cert.course_id
		 JOIN users u ON u.id = cert.user_id
		 WHERE cert.cert_uuid = $1`, certUUID,
	).Scan(&v.ID, &v.UserID, &v.CourseID, &v.AssessmentAttemptID, &v.IssuedAt, &v.CertUUID,
		&v.IssueType, &v.IssuedBy, &v.CourseTitle, &v.LearnerName, &v.RevokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CertificateView{}, ErrNotFound
		}
		return CertificateView{}, fmt.Errorf("certificates: get by uuid: %w", err)
	}
	return v, nil
}

// Revoke marks a course certificate in orgID revoked. ErrNotFound when it does
// not exist in that org, ErrAlreadyRevoked when already revoked; the update is
// conditional so concurrent revokes cannot overwrite the first reason.
func (r *Repo) Revoke(ctx context.Context, orgID, certID, revokedBy, reason string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE certificates cert SET revoked_at = now(), revoked_by = $3, revoked_reason = $4
		 FROM courses c
		 WHERE cert.id = $2 AND c.id = cert.course_id AND c.org_id = $1 AND cert.revoked_at IS NULL`,
		orgID, certID, revokedBy, reason)
	if err != nil {
		return fmt.Errorf("certificates: revoke: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var revoked bool
	err = r.pool.QueryRow(ctx,
		`SELECT cert.revoked_at IS NOT NULL FROM certificates cert
		 JOIN courses c ON c.id = cert.course_id
		 WHERE cert.id = $2 AND c.org_id = $1`, orgID, certID).Scan(&revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("certificates: revoke lookup: %w", err)
	}
	if revoked {
		return ErrAlreadyRevoked
	}
	return ErrNotFound
}

// ─── Certificate threshold (stored in courses.certificate_threshold_percent) ─────

// UpsertCertificateThreshold sets the certificate threshold percentage for a course.
func (r *Repo) UpsertCertificateThreshold(ctx context.Context, courseID string, thresholdPercent *int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE courses SET certificate_threshold_percent = $2, updated_at = now() WHERE id = $1`,
		courseID, thresholdPercent,
	)
	if err != nil {
		return fmt.Errorf("certificates: upsert certificate threshold: %w", err)
	}
	return nil
}

func (r *Repo) GetCertificateThreshold(ctx context.Context, courseID string) (*int, error) {
	var threshold *int
	err := r.pool.QueryRow(ctx,
		`SELECT certificate_threshold_percent FROM courses WHERE id = $1`, courseID,
	).Scan(&threshold)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("certificates: get certificate threshold: %w", err)
	}
	return threshold, nil
}
