package workspace

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestDeliveryMetricsFromEventLog pins the event-log metrics against a seeded
// history with fixed timestamps: cycle time (first in_progress -> done), stage
// time per status, doc turnaround and review rounds, bug density, code review
// rounds and cross-track blockers.
func TestDeliveryMetricsFromEventLog(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	t0 := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	from, to := t0.Add(-24*time.Hour), t0.Add(48*time.Hour)

	one := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("seed (%s): %v", sql, err)
		}
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed (%s): %v", sql, err)
		}
	}
	var orgID, userID, projectID, trackA, trackB string
	one(&orgID, `INSERT INTO organizations (slug, name) VALUES ('metrics-org', 'Metrics') RETURNING id`)
	one(&userID, `INSERT INTO users (email, name) VALUES ('metrics@`+testdomain.Domain+`', 'M') RETURNING id`)
	one(&projectID, `INSERT INTO workspace_projects (org_id, title, requirement, team_size_min, team_size_max, key_prefix, project_status, share_token, created_by)
		VALUES ($1, 'Metrics', repeat('r', 60), 2, 5, 'MET', 'active', 'metrics-token-aaaaaaaaaaaaaaaa', $2) RETURNING id`, orgID, userID)
	one(&trackA, `INSERT INTO project_tracks (project_id, name) VALUES ($1, 'A') RETURNING id`, projectID)
	one(&trackB, `INSERT INTO project_tracks (project_id, name) VALUES ($1, 'B') RETURNING id`, projectID)

	keyNum := 0
	item := func(typ, status string, track, feature *string) string {
		t.Helper()
		keyNum++
		var id string
		one(&id, `INSERT INTO work_items (project_id, key_num, type, title, status, track_id, feature_id, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			projectID, keyNum, typ, fmt.Sprintf("%s %d", typ, keyNum), status, track, feature, t0)
		return id
	}
	event := func(itemID, kind, toValue string, at time.Duration) {
		t.Helper()
		exec(`INSERT INTO work_item_events (project_id, item_id, kind, to_value, created_at) VALUES ($1, $2, $3, $4, $5)`,
			projectID, itemID, kind, toValue, t0.Add(at))
	}

	// Task: in_progress 2h -> in_review 1h -> in_progress 2h -> done: cycle 5h.
	task := item("task", "done", &trackA, nil)
	event(task, "status", "in_progress", 0)
	event(task, "status", "in_review", 2*time.Hour)
	event(task, "status", "in_progress", 3*time.Hour)
	event(task, "status", "done", 5*time.Hour)
	exec(`INSERT INTO work_item_reviews (project_id, item_id, target, verdict) VALUES ($1, $2, 'code', 'commented'), ($1, $2, 'code', 'approved')`, projectID, task)

	// Feature spec: submitted, sent back, resubmitted, approved 4h after creation.
	feature := item("feature", "in_progress", &trackA, nil)
	event(feature, "doc", DocInReview, time.Hour)
	event(feature, "doc", DocChangesRequested, 2*time.Hour)
	event(feature, "doc", DocInReview, 3*time.Hour)
	event(feature, "doc", DocApproved, 4*time.Hour)
	item("bug", "todo", &trackA, &feature)
	item("task", "todo", &trackA, &feature)

	// An open track-A item blocked by an open track-B item.
	blocked := item("task", "todo", &trackA, nil)
	blocker := item("task", "in_progress", &trackB, nil)
	exec(`INSERT INTO work_item_links (project_id, from_id, to_id, kind) VALUES ($1, $2, $3, 'blocks')`, projectID, blocker, blocked)

	cycles, err := repo.CycleTimeSamples(ctx, pool, projectID, from, to)
	if err != nil || len(cycles) != 1 || cycles[0].Hours != 5 || cycles[0].TrackID == nil || *cycles[0].TrackID != trackA {
		t.Fatalf("cycle samples = %+v, %v; want one 5h sample on track A", cycles, err)
	}
	stages, err := repo.StageHours(ctx, pool, projectID, from, to)
	if err != nil || fmt.Sprint(stages[ItemInProgress]) != "[2 2]" || fmt.Sprint(stages[ItemInReview]) != "[1]" {
		t.Fatalf("stage hours = %v, %v; want in_progress [2 2], in_review [1]", stages, err)
	}
	hours, rounds, err := repo.DocTurnaround(ctx, pool, projectID, from, to)
	if err != nil || fmt.Sprint(hours) != "[4]" || fmt.Sprint(rounds) != "[2]" {
		t.Fatalf("doc turnaround = %v rounds %v, %v; want [4] hours over [2] rounds", hours, rounds, err)
	}
	density, err := repo.BugDensity(ctx, pool, projectID)
	if err != nil || len(density) != 1 || density[0].Feature.ID != feature || density[0].Bugs != 1 || density[0].Tasks != 1 {
		t.Fatalf("bug density = %+v, %v; want the feature with 1 bug over 1 task", density, err)
	}
	mrRounds, err := repo.MRReviewRounds(ctx, pool, projectID, from, t0.Add(time.Hour*24*365))
	if err != nil || fmt.Sprint(mrRounds) != "[2]" {
		t.Fatalf("mr review rounds = %v, %v; want [2]", mrRounds, err)
	}
	tracks, err := repo.TrackMetricsRows(ctx, pool, projectID, t0)
	if err != nil || len(tracks) != 2 {
		t.Fatalf("tracks = %+v, %v", tracks, err)
	}
	for _, tm := range tracks {
		want := 0
		if tm.TrackID == trackA {
			want = 1
		}
		if tm.CrossTrackBlockers != want {
			t.Errorf("track %s cross-track blockers = %d, want %d", tm.Name, tm.CrossTrackBlockers, want)
		}
	}
}

// scheduleOverrunPct is slip as a share of the planned duration, not of the
// runway left, so a slip near the target is not inflated.
func TestScheduleOverrunPct(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	target := created.AddDate(0, 0, 30)
	cases := []struct {
		projected time.Time
		want      float64
	}{
		{target.AddDate(0, 0, -2), 0},
		{target.AddDate(0, 0, 6), 20},
		{target.AddDate(0, 0, 30), 100},
	}
	for _, c := range cases {
		if got := scheduleOverrunPct(created, target, c.projected); got != c.want {
			t.Errorf("scheduleOverrunPct(projected %s) = %v, want %v", c.projected.Format("2006-01-02"), got, c.want)
		}
	}
	if got := scheduleOverrunPct(target, target, target.AddDate(0, 0, 1)); got != 100 {
		t.Errorf("release created at its target: got %v, want 100", got)
	}
}
