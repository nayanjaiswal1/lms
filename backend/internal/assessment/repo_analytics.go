package assessment

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/pagination"
)

// AssessmentAnalytics summarises performance across all attempts of an assessment.
type AssessmentAnalytics struct {
	AssessmentID    string         `json:"assessment_id"`
	TotalAttempts   int            `json:"total_attempts"`
	Evaluated       int            `json:"evaluated"`
	AvgPercentage   float64        `json:"avg_percentage"`
	PassRate        float64        `json:"pass_rate"`
	AvgDurationSec  float64        `json:"avg_duration_sec"`
	HighScore       float64        `json:"high_score"`
	LowScore        float64        `json:"low_score"`
	ScoreBuckets    map[string]int `json:"score_buckets"`
	QuestionStats   []QuestionStat `json:"question_stats"`
	FlaggedAttempts int            `json:"flagged_attempts"`
}

// QuestionStat is the correctness rate for one question in an assessment.
type QuestionStat struct {
	QuestionID  string  `json:"question_id"`
	Title       string  `json:"title"`
	Type        string  `json:"type"`
	Answered    int     `json:"answered"`
	CorrectRate float64 `json:"correct_rate"`
	AvgPoints   float64 `json:"avg_points"`
}

// AssessmentAnalytics computes aggregate stats for one assessment within the org.
func (r *Repo) AssessmentAnalytics(ctx context.Context, orgID, assessmentID string) (AssessmentAnalytics, error) {
	out := AssessmentAnalytics{AssessmentID: assessmentID, ScoreBuckets: map[string]int{}}

	// Guard org ownership.
	var owns bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM assessments WHERE id = $1 AND org_id = $2)`,
		assessmentID, orgID).Scan(&owns); err != nil {
		return out, fmt.Errorf("assessment: analytics ownership: %w", err)
	}
	if !owns {
		return out, ErrNotFound
	}

	err := r.pool.QueryRow(ctx,
		`SELECT
		   count(*),
		   count(*) FILTER (WHERE status = 'evaluated'),
		   COALESCE(avg(percentage) FILTER (WHERE status = 'evaluated'), 0),
		   COALESCE(avg(CASE WHEN passed THEN 1.0 ELSE 0.0 END) FILTER (WHERE status = 'evaluated') * 100, 0),
		   COALESCE(avg(duration_seconds) FILTER (WHERE status = 'evaluated'), 0),
		   COALESCE(max(percentage) FILTER (WHERE status = 'evaluated'), 0),
		   COALESCE(min(percentage) FILTER (WHERE status = 'evaluated'), 0)
		 FROM assessment_attempts
		 WHERE assessment_id = $1 AND status IN ('submitted','evaluated','expired')`,
		assessmentID).Scan(&out.TotalAttempts, &out.Evaluated, &out.AvgPercentage,
		&out.PassRate, &out.AvgDurationSec, &out.HighScore, &out.LowScore)
	if err != nil {
		return out, fmt.Errorf("assessment: analytics aggregate: %w", err)
	}

	// Score distribution buckets (0-20 … 80-100).
	bucketRows, err := r.pool.Query(ctx,
		`SELECT width_bucket(percentage, 0, 100, 5) AS b, count(*)
		 FROM assessment_attempts
		 WHERE assessment_id = $1 AND status = 'evaluated' AND percentage IS NOT NULL
		 GROUP BY b ORDER BY b`, assessmentID)
	if err != nil {
		return out, fmt.Errorf("assessment: analytics buckets: %w", err)
	}
	labels := map[int]string{1: "0-20", 2: "20-40", 3: "40-60", 4: "60-80", 5: "80-100", 6: "80-100"}
	for bucketRows.Next() {
		var b, n int
		if err := bucketRows.Scan(&b, &n); err != nil {
			bucketRows.Close()
			return out, fmt.Errorf("assessment: scan bucket: %w", err)
		}
		out.ScoreBuckets[labels[b]] += n
	}
	bucketRows.Close()
	if err := bucketRows.Err(); err != nil {
		return out, fmt.Errorf("assessment.AssessmentAnalytics: %w", err)
	}

	// Per-question correctness.
	qRows, err := r.pool.Query(ctx,
		`SELECT q.id, q.title, q.type,
		        count(ans.*) FILTER (WHERE ans.evaluated_at IS NOT NULL),
		        COALESCE(avg(CASE WHEN ans.is_correct THEN 1.0 ELSE 0.0 END)
		                 FILTER (WHERE ans.evaluated_at IS NOT NULL) * 100, 0),
		        COALESCE(avg(ans.points_awarded) FILTER (WHERE ans.evaluated_at IS NOT NULL), 0)
		 FROM assessment_questions aq
		 JOIN questions q ON q.id = aq.question_id
		 LEFT JOIN attempt_answers ans ON ans.assessment_question_id = aq.id
		 LEFT JOIN assessment_attempts at ON at.id = ans.attempt_id AND at.status = 'evaluated'
		 WHERE aq.assessment_id = $1
		 GROUP BY q.id, q.title, q.type, aq.position
		 ORDER BY aq.position`, assessmentID)
	if err != nil {
		return out, fmt.Errorf("assessment: analytics questions: %w", err)
	}
	defer qRows.Close()
	for qRows.Next() {
		var qs QuestionStat
		if err := qRows.Scan(&qs.QuestionID, &qs.Title, &qs.Type, &qs.Answered, &qs.CorrectRate, &qs.AvgPoints); err != nil {
			return out, fmt.Errorf("assessment: scan question stat: %w", err)
		}
		out.QuestionStats = append(out.QuestionStats, qs)
	}
	if err := qRows.Err(); err != nil {
		return out, fmt.Errorf("assessment.AssessmentAnalytics: %w", err)
	}

	// Attempts with any critical proctoring event.
	if err := r.pool.QueryRow(ctx,
		`SELECT count(DISTINCT at.id)
		 FROM assessment_attempts at
		 JOIN attempt_events e ON e.attempt_id = at.id
		 WHERE at.assessment_id = $1 AND e.severity IN ('warning','critical')`,
		assessmentID).Scan(&out.FlaggedAttempts); err != nil {
		return out, fmt.Errorf("assessment: analytics flags: %w", err)
	}

	return out, nil
}

// StudentAnalytics is a learner's personal performance summary.
type StudentAnalytics struct {
	Completed     int     `json:"completed"`
	Passed        int     `json:"passed"`
	AvgPercentage float64 `json:"avg_percentage"`
	TotalTimeSec  int     `json:"total_time_sec"`
}

func (r *Repo) StudentAnalytics(ctx context.Context, orgID, userID string) (StudentAnalytics, error) {
	var out StudentAnalytics
	err := r.pool.QueryRow(ctx,
		`SELECT
		   count(*) FILTER (WHERE status = 'evaluated'),
		   count(*) FILTER (WHERE status = 'evaluated' AND passed),
		   COALESCE(avg(percentage) FILTER (WHERE status = 'evaluated'), 0),
		   COALESCE(sum(duration_seconds), 0)
		 FROM assessment_attempts
		 WHERE org_id = $1 AND user_id = $2`,
		orgID, userID).Scan(&out.Completed, &out.Passed, &out.AvgPercentage, &out.TotalTimeSec)
	if err != nil {
		return out, fmt.Errorf("assessment: student analytics: %w", err)
	}
	return out, nil
}

// OrgAnalytics is the organisation-wide assessment overview.
type OrgAnalytics struct {
	TotalAssessments int     `json:"total_assessments"`
	TotalQuestions   int     `json:"total_questions"`
	TotalAttempts    int     `json:"total_attempts"`
	AvgPassRate      float64 `json:"avg_pass_rate"`
	ActiveGroups     int     `json:"active_groups"`
}

// mentorGroupIDs, when non-nil, scopes every figure to those groups: their
// assigned assessments, their students' attempts and the groups themselves.
func (r *Repo) OrgAnalytics(ctx context.Context, orgID string, mentorGroupIDs []string) (OrgAnalytics, error) {
	var out OrgAnalytics
	const memberAttempts = `at.org_id = $1 AND ($2::text[] IS NULL OR EXISTS (
		   SELECT 1 FROM group_members gm WHERE gm.user_id = at.user_id AND gm.role = 'student' AND gm.group_id::text = ANY($2)))`
	err := r.pool.QueryRow(ctx,
		`SELECT
		   (SELECT count(*) FROM assessments a WHERE a.org_id = $1 AND a.status != 'archived'
		      AND ($2::text[] IS NULL OR EXISTS (SELECT 1 FROM content_assignments ca
		        WHERE ca.content_type = 'assessment' AND ca.content_id = a.id
		          AND ca.assignee_type = 'group' AND ca.assignee_id::text = ANY($2)))),
		   (SELECT count(*) FROM questions WHERE org_id = $1 AND status = 'active' AND $2::text[] IS NULL),
		   (SELECT count(*) FROM assessment_attempts at WHERE `+memberAttempts+` AND at.status IN ('submitted','evaluated','expired')),
		   (SELECT COALESCE(avg(CASE WHEN at.passed THEN 1.0 ELSE 0.0 END) * 100, 0)
		      FROM assessment_attempts at WHERE `+memberAttempts+` AND at.status = 'evaluated'),
		   (SELECT count(*) FROM groups g WHERE g.org_id = $1 AND g.status = 'active'
		      AND ($2::text[] IS NULL OR g.id::text = ANY($2)))`,
		orgID, mentorGroupIDs).Scan(&out.TotalAssessments, &out.TotalQuestions, &out.TotalAttempts,
		&out.AvgPassRate, &out.ActiveGroups)
	if err != nil {
		return out, fmt.Errorf("assessment: org analytics: %w", err)
	}
	return out, nil
}

// AttemptRow is a compact attempt record for staff result tables.
type AttemptRow struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	UserName      string    `json:"user_name"`
	UserEmail     string    `json:"user_email"`
	Status        string    `json:"status"`
	AttemptNumber int       `json:"attempt_number"`
	Percentage    *float64  `json:"percentage"`
	Passed        *bool     `json:"passed"`
	DurationSec   int       `json:"duration_sec"`
	Flags         int       `json:"flags"`
	createdAt     time.Time // page cursor key; not serialised
}

// ListAssessmentAttempts returns one page of an assessment's attempts, newest first (staff view).
func (r *Repo) ListAssessmentAttempts(ctx context.Context, orgID, assessmentID string, p pagination.Params) (pagination.Page[AttemptRow], error) {
	var afterID *string
	if p.AfterID != "" {
		afterID = &p.AfterID
	}
	rows, err := r.pool.Query(ctx,
		`SELECT at.id, at.user_id, u.name, u.email, at.status, at.attempt_number,
		        at.percentage, at.passed, at.duration_seconds,
		        (SELECT count(*) FROM attempt_events e
		           WHERE e.attempt_id = at.id AND e.severity IN ('warning','critical')),
		        at.created_at
		 FROM assessment_attempts at
		 JOIN users u ON u.id = at.user_id
		 JOIN assessments a ON a.id = at.assessment_id
		 WHERE at.assessment_id = $1 AND a.org_id = $2
		   AND ($3::timestamptz IS NULL OR (at.created_at, at.id) < ($3::timestamptz, $4::uuid))
		 ORDER BY at.created_at DESC, at.id DESC
		 LIMIT $5`, assessmentID, orgID, p.After, afterID, p.Fetch())
	if err != nil {
		return pagination.Page[AttemptRow]{}, fmt.Errorf("assessment: list attempts: %w", err)
	}
	defer rows.Close()

	out := []AttemptRow{}
	for rows.Next() {
		var a AttemptRow
		if err := rows.Scan(&a.ID, &a.UserID, &a.UserName, &a.UserEmail, &a.Status,
			&a.AttemptNumber, &a.Percentage, &a.Passed, &a.DurationSec, &a.Flags, &a.createdAt); err != nil {
			return pagination.Page[AttemptRow]{}, fmt.Errorf("assessment: scan attempt row: %w", err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return pagination.Page[AttemptRow]{}, fmt.Errorf("assessment: list attempts: %w", err)
	}
	return pagination.NewPage(out, p, func(a AttemptRow) (time.Time, string) { return a.createdAt, a.ID }), nil
}
