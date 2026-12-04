package revisionplan

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) IsCourseComplete(ctx context.Context, userID, courseID string) (bool, error) {
	var completed, total int
	err := r.pool.QueryRow(ctx,
		`SELECT
		   COUNT(*) FILTER (WHERE mp.status = 'completed'),
		   COUNT(*)
		 FROM course_modules cm
		 LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = $2
		 WHERE cm.course_id = $1 AND cm.deleted_at IS NULL`,
		courseID, userID,
	).Scan(&completed, &total)
	if err != nil {
		return false, fmt.Errorf("revisionplan: is course complete: %w", err)
	}
	return total > 0 && completed == total, nil
}

func (r *Repo) CreateOrResetShell(ctx context.Context, userID, courseID, orgID string) (RevisionPlan, error) {
	var p RevisionPlan
	err := r.pool.QueryRow(ctx,
		`INSERT INTO revision_plans (user_id, course_id, org_id, status)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, course_id) DO UPDATE
		   SET status = $4, generation_error = NULL, updated_at = now()
		 RETURNING id, user_id, course_id, org_id, status, generation_error, generated_at, created_at, updated_at`,
		userID, courseID, orgID, StatusGenerating,
	).Scan(&p.ID, &p.UserID, &p.CourseID, &p.OrgID, &p.Status, &p.GenerationError, &p.GeneratedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return RevisionPlan{}, fmt.Errorf("revisionplan: create or reset shell: %w", err)
	}
	return p, nil
}

func (r *Repo) GetByID(ctx context.Context, id string) (RevisionPlan, error) {
	var p RevisionPlan
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, course_id, org_id, status, generation_error, generated_at, created_at, updated_at
		 FROM revision_plans WHERE id = $1`, id,
	).Scan(&p.ID, &p.UserID, &p.CourseID, &p.OrgID, &p.Status, &p.GenerationError, &p.GeneratedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RevisionPlan{}, ErrNotFound
		}
		return RevisionPlan{}, fmt.Errorf("revisionplan: get by id: %w", err)
	}
	return p, nil
}

func (r *Repo) GetForUser(ctx context.Context, userID, courseID string) (RevisionPlan, error) {
	var p RevisionPlan
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, course_id, org_id, status, generation_error, generated_at, created_at, updated_at
		 FROM revision_plans WHERE user_id = $1 AND course_id = $2`,
		userID, courseID,
	).Scan(&p.ID, &p.UserID, &p.CourseID, &p.OrgID, &p.Status, &p.GenerationError, &p.GeneratedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RevisionPlan{}, ErrNotFound
		}
		return RevisionPlan{}, fmt.Errorf("revisionplan: get for user: %w", err)
	}
	if p.Status == StatusReady {
		topics, err := r.getTopics(ctx, p.ID)
		if err != nil {
			return RevisionPlan{}, err
		}
		p.Topics = topics
	}
	return p, nil
}

func (r *Repo) getTopics(ctx context.Context, planID string) ([]Topic, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, module_id, title, reason, recommendation, priority, position
		 FROM revision_plan_topics WHERE revision_plan_id = $1 ORDER BY position`,
		planID,
	)
	if err != nil {
		return nil, fmt.Errorf("revisionplan: get topics: %w", err)
	}
	defer rows.Close()
	topics := []Topic{}
	for rows.Next() {
		var t Topic
		if err := rows.Scan(&t.ID, &t.ModuleID, &t.Title, &t.Reason, &t.Recommendation, &t.Priority, &t.Position); err != nil {
			return nil, fmt.Errorf("revisionplan: scan topic: %w", err)
		}
		topics = append(topics, t)
	}
	return topics, rows.Err()
}

func (r *Repo) MarkFailed(ctx context.Context, planID, reason string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE revision_plans SET status = $1, generation_error = $2, updated_at = now() WHERE id = $3`,
		StatusFailed, reason, planID)
	if err != nil {
		return fmt.Errorf("revisionplan: mark failed: %w", err)
	}
	return nil
}

func (r *Repo) ReplaceTopics(ctx context.Context, planID string, topics []Topic) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("revisionplan: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM revision_plan_topics WHERE revision_plan_id = $1`, planID); err != nil {
		return fmt.Errorf("revisionplan: delete existing topics: %w", err)
	}
	for _, t := range topics {
		if _, err := tx.Exec(ctx,
			`INSERT INTO revision_plan_topics (revision_plan_id, module_id, title, reason, recommendation, priority, position)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			planID, t.ModuleID, t.Title, t.Reason, t.Recommendation, t.Priority, t.Position,
		); err != nil {
			return fmt.Errorf("revisionplan: insert topic %d: %w", t.Position, err)
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE revision_plans SET status = $1, generated_at = now(), generation_error = NULL, updated_at = now() WHERE id = $2`,
		StatusReady, planID,
	); err != nil {
		return fmt.Errorf("revisionplan: update plan status: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *Repo) GatherSignals(ctx context.Context, userID, courseID string) (CourseSignals, error) {
	var signals CourseSignals
	if err := r.pool.QueryRow(ctx, `SELECT title FROM courses WHERE id = $1`, courseID).Scan(&signals.CourseTitle); err != nil {
		return CourseSignals{}, fmt.Errorf("revisionplan: gather signals: course title: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT
		   cm.id, cm.title, cs.title,
		   COALESCE(la.text, ''),
		   COUNT(DISTINCT aa.id) FILTER (WHERE aq IS NOT NULL),
		   COUNT(DISTINCT aa.id) FILTER (WHERE aq IS NOT NULL AND aa.is_correct),
		   COUNT(DISTINCT aa.id) FILTER (WHERE aq IS NOT NULL AND aa.is_correct = false)
		 FROM course_modules cm
		 JOIN course_sections cs ON cs.id = cm.section_id
		 LEFT JOIN learning_annotations la ON la.source_id = cm.id AND la.user_id = $2 AND la.source_type='module' AND la.annotation_type='reflection'
		 LEFT JOIN assessments a ON a.parent_type='module' AND a.parent_id=cm.id AND a.type='knowledge_check'
		 LEFT JOIN assessment_attempts aat ON aat.assessment_id=a.id AND aat.user_id=$2
		 LEFT JOIN attempt_answers aa ON aa.attempt_id=aat.id
		 LEFT JOIN assessment_questions aq ON aq.id=aa.assessment_question_id
		 WHERE cm.course_id = $1 AND cm.type = 'notes' AND cm.deleted_at IS NULL
		 GROUP BY cm.id, cm.title, cs.title, la.text, cs.position, cm.position
		 HAVING la.text IS NOT NULL OR COUNT(aa.id) FILTER (WHERE aq IS NOT NULL) > 0
		 ORDER BY cs.position, cm.position`,
		courseID, userID,
	)
	if err != nil {
		return CourseSignals{}, fmt.Errorf("revisionplan: gather signals: modules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m ModuleSignal
		if err := rows.Scan(&m.ModuleID, &m.Title, &m.SectionTitle, &m.Reflection,
			&m.QuestionsTotal, &m.QuestionsEverCorrect, &m.WrongAttempts); err != nil {
			return CourseSignals{}, fmt.Errorf("revisionplan: gather signals: scan module: %w", err)
		}
		signals.Modules = append(signals.Modules, m)
	}
	if err := rows.Err(); err != nil {
		return CourseSignals{}, fmt.Errorf("revisionplan: gather signals: %w", err)
	}
	return signals, nil
}
