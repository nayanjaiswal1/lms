package assessment

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/pagination"

	"github.com/mindforge/backend/internal/groups"
)

type ResultSourceType string

const (
	ResultSourceCourse ResultSourceType = "course"
	ResultSourceGroup  ResultSourceType = "group"
	ResultSourceDirect ResultSourceType = "direct"
)

const resultAttemptsShown = 5

type ResultAttempt struct {
	ID         string  `json:"id"`
	Percentage float64 `json:"percentage"`
	Passed     bool    `json:"passed"`
}

type ResultPath struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type ResultSource struct {
	Type  ResultSourceType `json:"type"`
	ID    *string          `json:"id"`
	Title *string          `json:"title"`
	Slug  *string          `json:"slug"`
	Path  *ResultPath      `json:"path"`
}

type AssessmentResult struct {
	AssessmentID   string          `json:"assessment_id"`
	Title          string          `json:"title"`
	PassPercentage float64         `json:"pass_percentage"`
	AttemptCount   int             `json:"attempt_count"`
	BestPercentage float64         `json:"best_percentage"`
	Passed         bool            `json:"passed"`
	LastAt         time.Time       `json:"last_at"`
	Attempts       []ResultAttempt `json:"attempts"`
	Source         ResultSource    `json:"source"`
}

func (r *Repo) ListResultsForUser(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[AssessmentResult], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[AssessmentResult]{
		Select: `SELECT a.id, a.title, a.pass_percentage, res.attempts, res.best, res.passed, res.last_at,
		        (SELECT json_agg(json_build_object('id', l.id, 'percentage', l.percentage, 'passed', l.passed)
		                         ORDER BY l.at, l.attempt_number)
		           FROM (SELECT at.id, COALESCE(at.percentage, 0) AS percentage, COALESCE(at.passed, false) AS passed,
		                        COALESCE(at.evaluated_at, at.created_at) AS at, at.attempt_number
		                   FROM assessment_attempts at
		                  WHERE at.assessment_id = a.id AND at.org_id = $1 AND at.user_id = $2 AND at.status = 'evaluated'
		                  ORDER BY 4 DESC, 5 DESC
		                  LIMIT $3) l),
		        course.course_id, course.title, course.slug, path.name, path.slug, grp.id, grp.name
		 FROM (SELECT assessment_id, count(*) AS attempts, COALESCE(max(percentage), 0) AS best,
		              COALESCE(bool_or(passed), false) AS passed, max(COALESCE(evaluated_at, created_at)) AS last_at
		         FROM assessment_attempts
		        WHERE org_id = $1 AND user_id = $2 AND status = 'evaluated'
		        GROUP BY assessment_id) res
		 JOIN assessments a ON a.id = res.assessment_id` + courseLinkJoin + `
		 LEFT JOIN LATERAL (
		     SELECT p.name, p.slug
		       FROM user_paths up
		       JOIN paths p ON p.id = up.path_id
		      WHERE up.user_id = $2 AND p.deleted_at IS NULL AND (p.org_id IS NULL OR p.org_id = $1)
		        AND EXISTS (SELECT 1 FROM path_items pi
		                     WHERE pi.path_id = p.id AND pi.resource_type = 'course' AND pi.resource_id = course.course_id)
		      ORDER BY up.added_at DESC, p.id
		      LIMIT 1) path ON true
		 LEFT JOIN LATERAL (
		     SELECT g.id, g.name
		       FROM content_assignments ca
		       JOIN groups g ON g.id = ca.assignee_id AND g.org_id = $1
		       JOIN group_members gm ON gm.group_id = g.id AND gm.user_id = $2
		      WHERE ca.content_type = 'assessment' AND ca.content_id = a.id AND ca.assignee_type = $4
		      ORDER BY ca.assigned_at DESC, g.id
		      LIMIT 1) grp ON true
		 WHERE true`,
		Args:    []any{orgID, userID, resultAttemptsShown, groups.AssigneeGroup},
		TimeCol: "res.last_at",
		IDCol:   "a.id",
		Scan:    scanAssessmentResult,
		Key:     func(a AssessmentResult) (time.Time, string) { return a.LastAt, a.AssessmentID },
	})
	if err != nil {
		return pagination.Page[AssessmentResult]{}, fmt.Errorf("assessment: list results: %w", err)
	}
	return page, nil
}

func scanAssessmentResult(row pgx.Rows) (AssessmentResult, error) {
	var res AssessmentResult
	var courseID, courseTitle, courseSlug, pathName, pathSlug, groupID, groupName *string
	if err := row.Scan(&res.AssessmentID, &res.Title, &res.PassPercentage, &res.AttemptCount, &res.BestPercentage,
		&res.Passed, &res.LastAt, &res.Attempts,
		&courseID, &courseTitle, &courseSlug, &pathName, &pathSlug, &groupID, &groupName); err != nil {
		return res, fmt.Errorf("assessment: scan result: %w", err)
	}
	switch {
	case courseID != nil:
		res.Source = ResultSource{Type: ResultSourceCourse, ID: courseID, Title: courseTitle, Slug: courseSlug}
		if pathName != nil && pathSlug != nil {
			res.Source.Path = &ResultPath{Name: *pathName, Slug: *pathSlug}
		}
	case groupID != nil:
		res.Source = ResultSource{Type: ResultSourceGroup, ID: groupID, Title: groupName}
	default:
		res.Source = ResultSource{Type: ResultSourceDirect}
	}
	return res, nil
}
