package orgreports

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	performanceRows      = 10
	minQuestionLearners  = 5
	activeLearnerMembers = `SELECT user_id FROM org_members WHERE org_id = $1 AND status = 'active' AND role = 'learner'`
)

type TopCourse struct {
	CourseID  string `json:"course_id"`
	Title     string `json:"title"`
	Enrolled  int    `json:"enrolled"`
	Completed int    `json:"completed"`
}

type HardQuestion struct {
	QuestionID string `json:"question_id"`
	Title      string `json:"title"`
	Tried      int    `json:"tried"`
	Solved     int    `json:"solved"`
}

type Performance struct {
	Courses   []TopCourse    `json:"courses"`
	Questions []HardQuestion `json:"questions"`
}

func (s *Service) Performance(ctx context.Context, orgID string, from, to time.Time) (Performance, error) {
	var p Performance
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text, c.title, count(*)::int, count(*) FILTER (WHERE e.completed_at IS NOT NULL)::int
		FROM enrollments e JOIN courses c ON c.id = e.course_id
		WHERE c.org_id = $1 AND e.enrolled_at >= $2 AND e.enrolled_at < $3 AND e.user_id IN (`+activeLearnerMembers+`)
		GROUP BY c.id ORDER BY 3 DESC, 4 DESC, c.title, c.id LIMIT $4`, orgID, from, to, performanceRows)
	if err != nil {
		return Performance{}, fmt.Errorf("orgreports: top courses: %w", err)
	}
	if p.Courses, err = pgx.CollectRows(rows, pgx.RowToStructByPos[TopCourse]); err != nil {
		return Performance{}, fmt.Errorf("orgreports: top course rows: %w", err)
	}
	rows, err = s.pool.Query(ctx, `
		SELECT q.id::text, q.title, count(DISTINCT at.user_id)::int AS tried,
		       count(DISTINCT at.user_id) FILTER (WHERE aa.is_correct)::int AS solved
		FROM assessment_attempts at
		JOIN attempt_answers aa ON aa.attempt_id = at.id AND aa.is_correct IS NOT NULL
		JOIN questions q ON q.id = aa.question_id
		WHERE at.org_id = $1 AND at.status = 'evaluated' AND at.submitted_at >= $2 AND at.submitted_at < $3
		  AND at.user_id IN (`+activeLearnerMembers+`)
		GROUP BY q.id HAVING count(DISTINCT at.user_id) >= $4
		ORDER BY count(DISTINCT at.user_id) FILTER (WHERE aa.is_correct)::float8 / count(DISTINCT at.user_id), tried DESC, q.id
		LIMIT $5`, orgID, from, to, minQuestionLearners, performanceRows)
	if err != nil {
		return Performance{}, fmt.Errorf("orgreports: hardest questions: %w", err)
	}
	if p.Questions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HardQuestion]); err != nil {
		return Performance{}, fmt.Errorf("orgreports: hardest question rows: %w", err)
	}
	return p, nil
}
