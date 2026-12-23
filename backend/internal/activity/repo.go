package activity

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/usertz"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var eventsCTE = `
WITH ev AS (
	SELECT mp.completed_at AS occurred_at, '` + KindModuleCompleted + `' AS kind,
	       '` + KindModuleCompleted + `:'||mp.id AS key,
	       cm.title AS title, c.title AS summary,
	       mp.module_id::text AS ref_id, 'module' AS ref_type, c.slug AS ref_slug
	  FROM module_progress mp
	  JOIN course_modules cm ON cm.id = mp.module_id
	  JOIN courses c         ON c.id  = mp.course_id
	 WHERE mp.user_id = $1 AND mp.status = 'completed' AND mp.completed_at IS NOT NULL AND c.org_id = $2
	   AND cm.type <> 'assessment'

	UNION ALL
	SELECT e.completed_at, '` + KindCourseCompleted + `', '` + KindCourseCompleted + `:'||e.id,
	       c.title, NULL, e.course_id::text, 'course', c.slug
	  FROM enrollments e JOIN courses c ON c.id = e.course_id
	 WHERE e.user_id = $1 AND e.completed_at IS NOT NULL AND c.org_id = $2

	UNION ALL
	SELECT aa.submitted_at, '` + KindQuizAttempt + `', '` + KindQuizAttempt + `:'||aa.id,
	       a.title,
	       COALESCE(round(aa.percentage)::int::text || '%', '') ||
	         CASE WHEN aa.passed IS TRUE THEN ' - Passed' WHEN aa.passed IS FALSE THEN ' - Not passed' ELSE '' END,
	       aa.id::text, 'assessment_attempt', NULL
	  FROM assessment_attempts aa JOIN assessments a ON a.id = aa.assessment_id
	 WHERE aa.user_id = $1 AND aa.org_id = $2 AND aa.submitted_at IS NOT NULL AND a.type <> 'knowledge_check'

	UNION ALL
	SELECT lr.created_at, '` + KindReflection + `', '` + KindReflection + `:'||lr.id,
	       cm.title, left(lr.text, 200), lr.source_id::text, 'module', c.slug
	  FROM learning_annotations lr
	  JOIN course_modules cm ON cm.id = lr.source_id
	  JOIN courses c         ON c.id  = cm.course_id
	 WHERE lr.user_id = $1 AND lr.org_id = $2 AND lr.source_type = 'module' AND lr.annotation_type = 'reflection'

	UNION ALL
	SELECT ut.solved_at, '` + KindPathSolved + `', '` + KindPathSolved + `:'||ut.topic_key,
	       it.title, NULL, NULL, 'path_item', NULL
	  FROM user_topics ut
	  JOIN LATERAL (SELECT si.title FROM path_items si
	                  JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = ut.user_id
	                  JOIN paths p ON p.id = si.path_id
	                 WHERE si.topic_key = ut.topic_key
	                 ORDER BY p.name, si.order_index LIMIT 1) it ON true
	 WHERE ut.user_id = $1 AND ut.solved_at IS NOT NULL AND ` + topics.SolvedSQL("ut") + `

	UNION ALL
	SELECT ls.completed_at, '` + KindLabCompleted + `', '` + KindLabCompleted + `:'||ls.id,
	       ld.title, ls.score::text || ' pts', ls.lab_id::text, 'lab', NULL
	  FROM lab_sessions ls JOIN lab_definitions ld ON ld.id = ls.lab_id
	 WHERE ls.user_id = $1 AND ls.org_id = $2 AND ls.completed_at IS NOT NULL

	UNION ALL
	SELECT sr.completed_at, '` + KindCardReviewed + `', '` + KindCardReviewed + `:'||sr.id,
	       sc.front, 'Next review in ' || (sr.metadata->>'interval_days') || 'd', sr.subject_id, 'srs_card', NULL
	  FROM completions sr JOIN srs_items sc ON sc.id::text = sr.subject_id AND sc.user_id = sr.user_id
	 WHERE sr.user_id = $1 AND sr.subject_type = 'srs_item'

	UNION ALL
	SELECT la.created_at, 'annotation:' || la.annotation_type, 'annotation:' || la.annotation_type || ':' || la.id,
	       la.text, CASE WHEN la.annotation_type = 'mistake' THEN (la.meta->>'corrected_text')::text ELSE (la.meta->>'note')::text END,
	       la.source_id::text, la.source_type, NULL
	  FROM learning_annotations la
	 WHERE la.user_id = $1 AND la.annotation_type IN ('highlight', 'mistake')
)
`

var feedQuery = eventsCTE + `,
marked AS (
	SELECT ev.*,
	       CASE WHEN LAG(kind) OVER w = kind
	             AND LAG(title) OVER w IS NOT DISTINCT FROM title
	             AND LAG(occurred_at) OVER w - occurred_at <= interval '` + repeatWindow + `'
	            THEN 0 ELSE 1 END AS starts_group
	  FROM ev
	WINDOW w AS (ORDER BY occurred_at DESC, key DESC)
), grouped AS (
	SELECT marked.*,
	       SUM(starts_group) OVER (ORDER BY occurred_at DESC, key DESC) AS grp
	  FROM marked
), heads AS (
	SELECT DISTINCT ON (grp) occurred_at, kind, key, title, summary, ref_id, ref_type, ref_slug,
	       COUNT(*) OVER (PARTITION BY grp) AS repeats
	  FROM grouped
	 ORDER BY grp, occurred_at DESC, key DESC
)
SELECT occurred_at, kind, key, title, COALESCE(summary, ''),
       COALESCE(ref_id, ''), COALESCE(ref_type, ''), COALESCE(ref_slug, ''), repeats
  FROM heads
 WHERE ($3::timestamptz IS NULL OR (occurred_at, key) < ($3, $4))
 ORDER BY occurred_at DESC, key DESC
 LIMIT $5
`

var windowQuery = eventsCTE + `
SELECT occurred_at, kind, key, title, COALESCE(summary, ''),
       COALESCE(ref_id, ''), COALESCE(ref_type, ''), COALESCE(ref_slug, '')
  FROM ev
 WHERE occurred_at >= $3 AND occurred_at < $4
 ORDER BY occurred_at DESC, key DESC
 LIMIT $5
`

var countByKindQuery = eventsCTE + `
SELECT kind, COUNT(*)
  FROM ev
 WHERE occurred_at >= $3 AND occurred_at < $4
 GROUP BY kind
`

func (r *Repo) UserLocation(ctx context.Context, userID string) (*time.Location, error) {
	return usertz.Location(ctx, r.pool, userID)
}

func (r *Repo) List(ctx context.Context, userID, orgID string, loc *time.Location, cursorAt *time.Time, cursorKey string, limit int) ([]Entry, error) {
	rows, err := r.pool.Query(ctx, feedQuery, userID, orgID, cursorAt, cursorKey, limit)
	if err != nil {
		return nil, fmt.Errorf("activity: list: %w", err)
	}
	defer rows.Close()

	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.OccurredAt, &e.Kind, &e.Key, &e.Title, &e.Summary, &e.RefID, &e.RefType, &e.RefSlug, &e.Count); err != nil {
			return nil, fmt.Errorf("activity: scan feed entry: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("activity.List: %w", err)
	}
	for i := range out {
		out[i].Day = out[i].OccurredAt.In(loc).Format("2006-01-02")
	}
	return out, nil
}

func (r *Repo) ListWindow(ctx context.Context, userID, orgID string, from, to time.Time, limit int) ([]Entry, error) {
	rows, err := r.pool.Query(ctx, windowQuery, userID, orgID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("activity: list window: %w", err)
	}
	defer rows.Close()
	return scanEntries(rows)
}

func (r *Repo) CountByKind(ctx context.Context, userID, orgID string, from, to time.Time) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, countByKindQuery, userID, orgID, from, to)
	if err != nil {
		return nil, fmt.Errorf("activity: count by kind: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			return nil, fmt.Errorf("activity: scan kind count: %w", err)
		}
		out[kind] = n
	}
	return out, rows.Err()
}

func scanEntries(rows pgx.Rows) ([]Entry, error) {
	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.OccurredAt, &e.Kind, &e.Key, &e.Title, &e.Summary, &e.RefID, &e.RefType, &e.RefSlug); err != nil {
			return nil, fmt.Errorf("activity: scan entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
