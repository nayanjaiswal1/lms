package feedback

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("feedback: not found")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Upsert(ctx context.Context, orgID *string, userID string, req SubmitRequest) (Feedback, error) {
	var f Feedback
	err := r.pool.QueryRow(ctx,
		`INSERT INTO feedback (org_id, subject_type, subject_id, user_id, kind, rating, experience, comment, skipped_at, helpful)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CASE WHEN $9 THEN now() ELSE NULL END, $10)
		 ON CONFLICT (kind, subject_type, subject_id, user_id) DO UPDATE
		   SET rating     = EXCLUDED.rating,
		       experience = EXCLUDED.experience,
		       helpful    = EXCLUDED.helpful,
		       comment    = EXCLUDED.comment,
		       skipped_at = EXCLUDED.skipped_at,
		       updated_at = now()
		 RETURNING `+feedbackColumns,
		orgID, req.SubjectType, req.SubjectID, userID, req.Kind, req.Rating, req.Experience, req.Comment, req.Skip, req.Helpful,
	).Scan(feedbackDest(&f)...)
	if err != nil {
		return Feedback{}, fmt.Errorf("feedback: upsert: %w", err)
	}
	return f, nil
}

const feedbackColumns = `id, org_id, subject_type, subject_id, user_id, kind, rating, experience, comment, skipped_at, created_at, updated_at, helpful`

func feedbackDest(f *Feedback) []any {
	return []any{&f.ID, &f.OrgID, &f.SubjectType, &f.SubjectID, &f.UserID, &f.Kind,
		&f.Rating, &f.Experience, &f.Comment, &f.SkippedAt, &f.CreatedAt, &f.UpdatedAt, &f.Helpful}
}

func (r *Repo) ListPublic(ctx context.Context, orgID *string, subjectType SubjectType, subjectID string, limit int) ([]PublicReview, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT f.id, u.name, p.current_role, f.rating, f.comment, f.created_at
		 FROM feedback f
		 JOIN users u ON u.id = f.user_id
		 LEFT JOIN user_profiles p ON p.user_id = u.id
		 WHERE f.org_id IS NOT DISTINCT FROM $1 AND f.kind = 'rating' AND f.subject_type = $2 AND f.subject_id = $3
		   AND f.rating IS NOT NULL AND f.comment IS NOT NULL AND f.comment != ''
		 ORDER BY f.created_at DESC
		 LIMIT $4`,
		orgID, subjectType, subjectID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("feedback: list public reviews: %w", err)
	}
	defer rows.Close()

	out := []PublicReview{}
	for rows.Next() {
		var rv PublicReview
		if err := rows.Scan(&rv.ID, &rv.ReviewerName, &rv.ReviewerRole, &rv.Rating, &rv.Comment, &rv.CreatedAt); err != nil {
			return nil, fmt.Errorf("feedback: scan public review: %w", err)
		}
		out = append(out, rv)
	}
	return out, rows.Err()
}

func (r *Repo) EnrolledInModuleCourse(ctx context.Context, orgID, userID, moduleID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM course_modules cm
		     JOIN courses c ON c.id = cm.course_id AND c.org_id = $1
		     JOIN enrollments e ON e.course_id = cm.course_id AND e.user_id = $2
		     WHERE cm.id = $3 AND cm.deleted_at IS NULL)`,
		orgID, userID, moduleID,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("feedback: check lesson enrollment: %w", err)
	}
	return ok, nil
}

func (r *Repo) GetMine(ctx context.Context, kind Kind, subjectType SubjectType, subjectID, userID string) (Feedback, error) {
	var f Feedback
	err := r.pool.QueryRow(ctx,
		`SELECT `+feedbackColumns+` FROM feedback
		 WHERE kind = $1 AND subject_type = $2 AND subject_id = $3 AND user_id = $4`,
		kind, subjectType, subjectID, userID,
	).Scan(feedbackDest(&f)...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Feedback{}, ErrNotFound
		}
		return Feedback{}, fmt.Errorf("feedback: get mine: %w", err)
	}
	return f, nil
}
