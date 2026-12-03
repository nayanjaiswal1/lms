package learnhub

import (
	"context"
	"fmt"
	"github.com/mindforge/backend/internal/usertz"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

// NewRepo constructs a Repo over the shared connection pool.
func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// statsQuery computes every Learn hub card's count in a single round trip.
// Each subquery mirrors the WHERE-clause scoping of the domain's own
// existing list endpoint (see the comment above each block) so the numbers
// shown here always agree with what that endpoint would return — this
// query only replaces "fetch every row" with "count the rows", it does not
// change which rows count.
//
//   - enrollments: courses.Repo.GetMyEnrollments's WHERE (user + course org, not archived)
//   - roadmap: the user's generated paths (goal_description set, not deleted), then picks the same
//     roadmap the frontend used to pick via `find(status==='active') ??
//     roadmaps[0]` out of a DESC-by-created_at list — ORDER BY
//     (status='active') DESC, created_at DESC LIMIT 1 is exactly that.
//   - prep plans: interviewprep.Repo.ListPlans's WHERE (user only)
//   - pending assessments: assessment.Repo.ListAssignedForUser's WHERE,
//     plus the same "fully spent and passed" exclusion the frontend applied
//     client-side (attempts_used >= max_attempts && best_passed)
//   - highlights: highlights.Repo.ListByUser's WHERE with savedOnly=true
//     (the hub always calls getMyHighlights(true))
//   - due cards: srs.Repo.GetDueCards's WHERE, as a COUNT instead of a list
//   - paths: paths.Repo.ListUserPaths's WHERE/JOINs, summed across paths
//   - wiki spaces: wiki.Repo.ListSpaces's WHERE (org only)
//   - interview-exp posts: interviewexp.Repo.ListPosts's WHERE with no
//     filters applied (the hub always calls listPosts({}))
const statsQuery = `
WITH target_roadmap AS (
	SELECT id FROM paths
	 WHERE created_by = $1 AND goal_description IS NOT NULL AND deleted_at IS NULL
	 ORDER BY (status = 'active') DESC, created_at DESC
	 LIMIT 1
),
path_counts AS (
	SELECT COUNT(si.id) AS item_count,
	       COUNT(si.id) FILTER (WHERE upp.status = 'done' AND pia.topic_tag IS NOT NULL) AS solved_count
	  FROM user_paths us
	  JOIN paths s ON s.id = us.path_id AND s.goal_description IS NULL AND s.deleted_at IS NULL
	  LEFT JOIN path_items si ON si.path_id = s.id
	  LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
	  LEFT JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = us.user_id
	 WHERE us.user_id = $1
	 GROUP BY s.id
)
SELECT
	(SELECT COUNT(*) FROM enrollments e JOIN courses c ON c.id = e.course_id
	  WHERE e.user_id = $1 AND c.org_id = $2 AND e.archived_at IS NULL),

	(SELECT COUNT(*) > 0 FROM target_roadmap),
	(SELECT COUNT(*) FROM path_items WHERE path_id = (SELECT id FROM target_roadmap)),
	(SELECT COUNT(*) FROM path_items si
	   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $1 AND upp.status = 'done'
	   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = $1
	  WHERE si.path_id = (SELECT id FROM target_roadmap)),

	(SELECT COUNT(*) FROM interview_prep_plans WHERE user_id = $1),

	(SELECT COUNT(*) FROM assessments a
	  WHERE a.org_id = $2
	    AND a.status IN ('published','scheduled','active')
	    AND EXISTS (
	      SELECT 1 FROM content_assignments ca
	      WHERE ca.content_type = 'assessment' AND ca.content_id = a.id
	        AND ((ca.assignee_type = 'user' AND ca.assignee_id = $1)
	          OR (ca.assignee_type = 'group' AND ca.assignee_id IN
	              (SELECT group_id FROM group_members WHERE user_id = $1)))
	    )
	    AND NOT (
	      (SELECT COUNT(*) FROM assessment_attempts at
	         WHERE at.assessment_id = a.id AND at.user_id = $1
	           AND at.status IN ('submitted','evaluating','evaluated','eval_failed','expired')) >= a.max_attempts
	      AND COALESCE((SELECT bool_or(at.passed) FROM assessment_attempts at
	             WHERE at.assessment_id = a.id AND at.user_id = $1 AND at.status = 'evaluated'), FALSE)
	    )
	),

	(SELECT COUNT(*) FROM learning_annotations WHERE user_id = $1 AND annotation_type = 'highlight' AND saved_for_revision = TRUE),

	(SELECT COUNT(*) FROM srs_items WHERE user_id = $1 AND subject_type = 'card' AND due_at::date <= $3::date),

	COALESCE((SELECT SUM(item_count) FROM path_counts), 0),
	COALESCE((SELECT SUM(solved_count) FROM path_counts), 0),

	(SELECT COUNT(*) FROM interview_exp_posts WHERE deleted_at IS NULL)
`

// GetStats computes every Learn hub card's count for userID/orgID in one
// query — see statsQuery's doc comment for how each subquery maps back to
// the domain endpoint it replaces.
func (r *Repo) GetStats(ctx context.Context, userID, orgID string) (Stats, error) {
	var s Stats
	today, err := usertz.Today(ctx, r.pool, userID)
	if err != nil {
		return s, fmt.Errorf("learnhub: get stats: %w", err)
	}
	err = r.pool.QueryRow(ctx, statsQuery, userID, orgID, today).Scan(
		&s.EnrollmentCount,
		&s.HasRoadmap, &s.RoadmapModuleCount, &s.RoadmapCompletedCount,
		&s.PrepPlanCount,
		&s.PendingAssessmentCount,
		&s.SavedHighlightCount,
		&s.DueCardCount,
		&s.PathTotalCount, &s.PathSolvedCount,
		&s.InterviewExpPostCount,
	)
	if err != nil {
		return Stats{}, fmt.Errorf("learnhub: get stats: %w", err)
	}
	return s, nil
}
