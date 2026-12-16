package mistakes

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func seedMistake(t *testing.T, pool *pgxpool.Pool, userID, category string, daysAgo int) {
	t.Helper()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO learning_annotations (user_id, source_type, annotation_type, text, meta, created_at)
		 VALUES ($1, 'chat', 'mistake', $2, jsonb_build_object('category', $3::text, 'corrected_text', 'fixed'), now() - make_interval(days => $4))`,
		userID, category+" wrong "+time.Now().Format(time.RFC3339Nano), category, daysAgo); err != nil {
		t.Fatalf("seed mistake: %v", err)
	}
}

func TestWeakSpotsGroupsPhrasingsAndIsolatesUsers(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var me, other string
	for i, dst := range []*string{&me, &other} {
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`,
			[]string{"ws-me@", "ws-other@"}[i]+testdomain.Domain).Scan(dst); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}

	seedMistake(t, pool, me, "Off-by-one", 4)
	seedMistake(t, pool, me, "off by one", 2)
	seedMistake(t, pool, me, "OFF_BY_ONE", 1)
	seedMistake(t, pool, me, "tense", 0)
	seedMistake(t, pool, other, "off-by-one", 0)

	all, err := repo.WeakSpots(ctx, me, WeakSpotFilter{Statuses: []string{}})
	if err != nil {
		t.Fatalf("WeakSpots: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("want 2 weak spots (off-by-one, tense), got %d: %+v", len(all), all)
	}
	if all[0].Total != 3 || all[0].Open != 3 || all[0].Status != StatusRecurring {
		t.Fatalf("off-by-one group wrong: %+v", all[0])
	}
	if all[1].Status != StatusNew {
		t.Fatalf("tense must be new: %+v", all[1])
	}

	improving, err := repo.WeakSpots(ctx, me, WeakSpotFilter{Statuses: weakSpotViews["improving"]})
	if err != nil || len(improving) != 0 {
		t.Fatalf("improving view must be empty, got %+v err=%v", improving, err)
	}
}

func TestStatusFollowsKnowledgePoint(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var uid string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, "kp-status@"+testdomain.Domain).Scan(&uid); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('kp-status', 'KP') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, orgID, uid); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by) VALUES ($1, 'knowledge_memory', true, $2)`, orgID, uid); err != nil {
		t.Fatalf("enable flag: %v", err)
	}
	for i, status := range []string{"fixed", "gap"} {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO learning_annotations (user_id, source_type, annotation_type, text, meta)
			 VALUES ($1, 'chat', 'mistake', 'x', jsonb_build_object('category', $2::text)) RETURNING id`, uid, status).Scan(&id); err != nil {
			t.Fatalf("seed mistake: %v", err)
		}
		point := "p" + status
		if _, err := pool.Exec(ctx,
			`INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref, status) VALUES ($1, 'c', $2, $2, 'c', $3, $4)`, uid, point, i+1, status); err != nil {
			t.Fatalf("seed state: %v", err)
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO concept_attempts (user_id, concept_key, point_key, outcome, source, idem_key, occurred_at) VALUES ($1, 'c', $2, 'miss', 'mistake', 'm:'||$3::text, now())`, uid, point, id); err != nil {
			t.Fatalf("seed attempt: %v", err)
		}
	}
	got, err := NewRepo(pool).List(ctx, uid, ListFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	want := map[string]string{"fixed": StatusResolved, "gap": StatusNew}
	for _, e := range got {
		if e.Status != want[e.Category] {
			t.Errorf("%s: status %q, want %q", e.Category, e.Status, want[e.Category])
		}
	}
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d", len(got))
	}
}

func TestWeakSpotsGroupByPointNotGenericCategory(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var me string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, "ws-point@"+testdomain.Domain).Scan(&me); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	for _, point := range []string{"Goroutine leaks", "Goroutine leaks", "SQL isolation levels"} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO learning_annotations (user_id, source_type, annotation_type, text, meta)
			 VALUES ($1, 'chat', 'mistake', 'x', jsonb_build_object('category', 'wrong concept', 'sub_topic', $2::text))`, me, point); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	spots, err := NewRepo(pool).WeakSpots(ctx, me, WeakSpotFilter{Statuses: []string{}})
	if err != nil {
		t.Fatalf("WeakSpots: %v", err)
	}
	if len(spots) != 2 || spots[0].Topic != "Goroutine leaks" || spots[0].Total != 2 || spots[0].Category != "wrong concept" {
		t.Fatalf("want one spot per point, got %+v", spots)
	}
}
