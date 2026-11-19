package skillgap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxTargets           = 50
	maxCourseResources   = 3
	maxProblemResources  = 5
	defaultCourseMinutes = 600
	problemMinutes       = 60
)

type Repo struct{ pool *pgxpool.Pool }

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

type Target struct {
	Skill string
	Level Level
}

type Evidence struct{ Correct, Total int }

// Targets returns the goal's targets: the org's own if it defined any for the
// goal, else the platform defaults (org_id IS NULL).
func (r *Repo) Targets(ctx context.Context, orgID, goal string) ([]Target, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT skill, target_level FROM skill_targets
		WHERE goal = $2 AND org_id IS NOT DISTINCT FROM (
		    CASE WHEN EXISTS (SELECT 1 FROM skill_targets WHERE goal = $2 AND org_id = $1) THEN $1::uuid END)
		ORDER BY skill LIMIT $3`, orgID, goal, maxTargets)
	if err != nil {
		return nil, fmt.Errorf("skillgap: targets: %w", err)
	}
	defer rows.Close()
	out := []Target{}
	for rows.Next() {
		var t Target
		var lvl int16
		if err := rows.Scan(&t.Skill, &lvl); err != nil {
			return nil, fmt.Errorf("skillgap: scan target: %w", err)
		}
		t.Level = Level(lvl)
		out = append(out, t)
	}
	return out, rows.Err()
}

// Evidence counts the user's graded answers per skill, matching question tags
// case-insensitively. Coding answers are graded into attempt_answers.is_correct
// too, so one source covers quizzes and coding without double counting.
func (r *Repo) Evidence(ctx context.Context, userID, orgID string, skills []string) (map[string]Evidence, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT lower(t), COUNT(*), COUNT(*) FILTER (WHERE aa.is_correct)
		FROM attempt_answers aa
		JOIN assessment_attempts at ON at.id = aa.attempt_id
		JOIN questions q ON q.id = aa.question_id
		CROSS JOIN LATERAL unnest(q.tags) t
		WHERE at.user_id = $1 AND at.org_id = $2 AND aa.is_correct IS NOT NULL AND lower(t) = ANY($3)
		GROUP BY 1`, userID, orgID, skills)
	if err != nil {
		return nil, fmt.Errorf("skillgap: evidence: %w", err)
	}
	defer rows.Close()
	out := map[string]Evidence{}
	for rows.Next() {
		var skill string
		var e Evidence
		if err := rows.Scan(&skill, &e.Total, &e.Correct); err != nil {
			return nil, fmt.Errorf("skillgap: scan evidence: %w", err)
		}
		out[skill] = e
	}
	return out, rows.Err()
}

// Resource is a course or practice problem that targets a skill.
type Resource struct {
	Kind       string `json:"kind"` // "course" or "problem"
	ID         string `json:"id"`   // course id, or the published assessment id holding the problem
	Title      string `json:"title"`
	EstMinutes int    `json:"est_minutes"`
}

// Resources lists, within the caller's org: published courses tagged with the
// skill that the user has not completed, then active coding problems tagged
// with it at the target difficulty that sit in a published assessment.
func (r *Repo) Resources(ctx context.Context, userID, orgID, skill string, target Level) ([]Resource, error) {
	courses, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.title, COALESCE(round(c.estimated_hours * 60)::int, $4)
		FROM courses c
		WHERE c.org_id = $1 AND c.status = 'published'
		  AND EXISTS (SELECT 1 FROM unnest(c.tags) t WHERE lower(t) = $2)
		  AND NOT EXISTS (SELECT 1 FROM enrollments e WHERE e.course_id = c.id AND e.user_id = $3 AND e.completed_at IS NOT NULL)
		ORDER BY c.title LIMIT $5`, orgID, skill, userID, defaultCourseMinutes, maxCourseResources)
	if err != nil {
		return nil, fmt.Errorf("skillgap: course resources: %w", err)
	}
	out, err := scanResources(courses, "course", []Resource{})
	if err != nil {
		return nil, err
	}
	problems, err := r.pool.Query(ctx, `
		SELECT DISTINCT ON (q.id) a.id::text, q.title, $4::int
		FROM questions q
		JOIN assessment_questions aq ON aq.question_id = q.id
		JOIN assessments a ON a.id = aq.assessment_id AND a.status = 'published'
		WHERE q.org_id = $1 AND q.type = 'coding' AND q.status = 'active' AND q.difficulty = $3
		  AND EXISTS (SELECT 1 FROM unnest(q.tags) t WHERE lower(t) = $2)
		ORDER BY q.id LIMIT $5`, orgID, skill, difficultyFor(target), problemMinutes, maxProblemResources)
	if err != nil {
		return nil, fmt.Errorf("skillgap: problem resources: %w", err)
	}
	return scanResources(problems, "problem", out)
}

// difficultyFor picks practice one notch below an expert target (expert is
// built on advanced practice), else the target level itself.
func difficultyFor(target Level) string {
	if target == Expert {
		return Advanced.String()
	}
	return target.String()
}

func scanResources(rows pgx.Rows, kind string, out []Resource) ([]Resource, error) {
	defer rows.Close()
	for rows.Next() {
		res := Resource{Kind: kind}
		if err := rows.Scan(&res.ID, &res.Title, &res.EstMinutes); err != nil {
			return nil, fmt.Errorf("skillgap: scan %s resource: %w", kind, err)
		}
		out = append(out, res)
	}
	return out, rows.Err()
}
