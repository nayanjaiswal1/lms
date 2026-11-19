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

// Different phrasings of one category are one weak spot, the status rolls up
// across them, and another user's mistakes never show.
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
	seedMistake(t, pool, me, "Off-by-one", 3)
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
