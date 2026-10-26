package workspace

import (
	"context"
	"fmt"
	"time"
)

// Delivery and quality metrics read from the item event log (§16.2–16.3,
// docs/project-workspace-plan/05-metrics-and-tests.md). Every sample is an
// interval that ended inside [from, to].

// cycleSample is one item's cycle time: its first move to in_progress to the
// first done after it, in hours. TrackID is the item's track (nil = none).
type cycleSample struct {
	TrackID *string
	Hours   float64
}

// CycleTimeSamples returns the cycle time of every item that first reached
// done (after starting work) inside [from, to].
func (r *Repo) CycleTimeSamples(ctx context.Context, db DBTX, projectID string, from, to time.Time) ([]cycleSample, error) {
	rows, err := db.Query(ctx,
		`WITH started AS (
		   SELECT e.item_id, min(e.created_at) AS at
		     FROM work_item_events e
		    WHERE e.project_id = $1 AND e.kind = 'status' AND e.to_value = $4
		    GROUP BY e.item_id
		 ), finished AS (
		   SELECT s.item_id, s.at AS started_at,
		          (SELECT min(e.created_at) FROM work_item_events e
		            WHERE e.item_id = s.item_id AND e.kind = 'status' AND e.to_value = $5 AND e.created_at > s.at) AS done_at
		     FROM started s
		 )
		 SELECT w.track_id, EXTRACT(EPOCH FROM (f.done_at - f.started_at)) / 3600.0
		   FROM finished f JOIN work_items w ON w.id = f.item_id
		  WHERE f.done_at BETWEEN $2 AND $3`,
		projectID, from, to, ItemInProgress, ItemDone)
	if err != nil {
		return nil, fmt.Errorf("workspace: cycle time samples: %w", err)
	}
	defer rows.Close()
	out := []cycleSample{}
	for rows.Next() {
		var s cycleSample
		if err := rows.Scan(&s.TrackID, &s.Hours); err != nil {
			return nil, fmt.Errorf("workspace: scan cycle time sample: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// stageTimeStatuses are the working stages Stage time breaks cycle time into.
var stageTimeStatuses = []string{ItemInProgress, ItemInReview, ItemTesting, ItemBlocked}

// StageHours returns, per working stage, the hours of every stay in it that
// ended (the item moved on) inside [from, to] — where items wait is the
// bottleneck.
func (r *Repo) StageHours(ctx context.Context, db DBTX, projectID string, from, to time.Time) (map[string][]float64, error) {
	rows, err := db.Query(ctx,
		`SELECT status, EXTRACT(EPOCH FROM (left_at - entered_at)) / 3600.0
		   FROM (SELECT e.to_value AS status, e.created_at AS entered_at,
		                LEAD(e.created_at) OVER (PARTITION BY e.item_id ORDER BY e.created_at, e.id) AS left_at
		           FROM work_item_events e
		          WHERE e.project_id = $1 AND e.kind = 'status') s
		  WHERE status = ANY($4::text[]) AND left_at BETWEEN $2 AND $3`,
		projectID, from, to, stageTimeStatuses)
	if err != nil {
		return nil, fmt.Errorf("workspace: stage hours: %w", err)
	}
	defer rows.Close()
	out := map[string][]float64{}
	for rows.Next() {
		var status string
		var hours float64
		if err := rows.Scan(&status, &hours); err != nil {
			return nil, fmt.Errorf("workspace: scan stage hours: %w", err)
		}
		out[status] = append(out[status], hours)
	}
	return out, rows.Err()
}

// DocTurnaround returns, for every feature whose spec was first approved
// inside [from, to], the hours from the feature's creation (its draft) to that
// approval, and how many times it was submitted for review before it.
func (r *Repo) DocTurnaround(ctx context.Context, db DBTX, projectID string, from, to time.Time) (hours []float64, rounds []int, err error) {
	rows, err := db.Query(ctx,
		`WITH approved AS (
		   SELECT e.item_id, min(e.created_at) AS at
		     FROM work_item_events e
		    WHERE e.project_id = $1 AND e.kind = 'doc' AND e.to_value = $4
		    GROUP BY e.item_id
		 )
		 SELECT EXTRACT(EPOCH FROM (a.at - w.created_at)) / 3600.0,
		        (SELECT count(*) FROM work_item_events e
		          WHERE e.item_id = a.item_id AND e.kind = 'doc' AND e.to_value = $5 AND e.created_at <= a.at)
		   FROM approved a JOIN work_items w ON w.id = a.item_id
		  WHERE a.at BETWEEN $2 AND $3`,
		projectID, from, to, DocApproved, DocInReview)
	if err != nil {
		return nil, nil, fmt.Errorf("workspace: doc turnaround: %w", err)
	}
	defer rows.Close()
	hours, rounds = []float64{}, []int{}
	for rows.Next() {
		var h float64
		var n int
		if err := rows.Scan(&h, &n); err != nil {
			return nil, nil, fmt.Errorf("workspace: scan doc turnaround: %w", err)
		}
		hours = append(hours, h)
		rounds = append(rounds, n)
	}
	return hours, rounds, rows.Err()
}

// RequirementQuestionStats counts the project's requirement questions (asked,
// answered, assumptions) and the median hours an answered one waited.
func (r *Repo) RequirementQuestionStats(ctx context.Context, db DBTX, projectID string) (RequirementClarity, error) {
	var rc RequirementClarity
	err := db.QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE answered_at IS NOT NULL), count(*) FILTER (WHERE is_assumption),
		        percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (answered_at - created_at)) / 3600.0)
		          FILTER (WHERE answered_at IS NOT NULL)
		   FROM requirement_questions WHERE project_id = $1`,
		projectID,
	).Scan(&rc.Asked, &rc.Answered, &rc.Assumptions, &rc.MedianAnswerHrs)
	if err != nil {
		return RequirementClarity{}, fmt.Errorf("workspace: requirement question stats: %w", err)
	}
	return rc, nil
}

// bugDensityLimit caps the bug density list to the features worst hit.
const bugDensityLimit = 10

// BugDensity returns the features with bugs linked to them (feature_id), most
// bugs first, with their task counts — bugs ÷ tasks is the density.
func (r *Repo) BugDensity(ctx context.Context, db DBTX, projectID string) ([]FeatureDensity, error) {
	rows, err := db.Query(ctx,
		`SELECT f.id, p.key_prefix || '-' || f.key_num, f.type, f.title, f.status,
		        count(c.id) FILTER (WHERE c.type = 'bug'), count(c.id) FILTER (WHERE c.type = 'task')
		   FROM work_items f
		   JOIN workspace_projects p ON p.id = f.project_id
		   LEFT JOIN work_items c ON c.feature_id = f.id AND c.archived_at IS NULL
		  WHERE f.project_id = $1 AND f.type = 'feature' AND f.archived_at IS NULL
		  GROUP BY f.id, p.key_prefix
		 HAVING count(c.id) FILTER (WHERE c.type = 'bug') > 0
		  ORDER BY 6 DESC, 2
		  LIMIT $2`,
		projectID, bugDensityLimit)
	if err != nil {
		return nil, fmt.Errorf("workspace: bug density: %w", err)
	}
	defer rows.Close()
	out := []FeatureDensity{}
	for rows.Next() {
		var fd FeatureDensity
		if err := rows.Scan(&fd.Feature.ID, &fd.Feature.Key, &fd.Feature.Type, &fd.Feature.Title, &fd.Feature.Status, &fd.Bugs, &fd.Tasks); err != nil {
			return nil, fmt.Errorf("workspace: scan bug density: %w", err)
		}
		out = append(out, fd)
	}
	return out, rows.Err()
}

// MRReviewRounds returns, per item whose code was reviewed inside [from, to],
// how many code review verdicts it took.
func (r *Repo) MRReviewRounds(ctx context.Context, db DBTX, projectID string, from, to time.Time) ([]float64, error) {
	rows, err := db.Query(ctx,
		`SELECT count(*) FROM work_item_reviews
		  WHERE project_id = $1 AND target = $4 AND created_at BETWEEN $2 AND $3
		  GROUP BY item_id`,
		projectID, from, to, ReviewTargetCode)
	if err != nil {
		return nil, fmt.Errorf("workspace: mr review rounds: %w", err)
	}
	defer rows.Close()
	out := []float64{}
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("workspace: scan mr review rounds: %w", err)
		}
		out = append(out, float64(n))
	}
	return out, rows.Err()
}
