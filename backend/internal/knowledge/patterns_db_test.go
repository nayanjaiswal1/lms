package knowledge

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

func TestRefreshPatterns_DerivesSignalsAndIsIdempotent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "patterns")
	other := seedUser(t, pool, "patterns-other")
	now := time.Now().UTC()

	miss := func(user, concept, sig, conn string, daysAgo int, voided bool) {
		t.Helper()
		var v any
		if voided {
			v = now
		}
		if _, err := pool.Exec(ctx, `INSERT INTO concept_attempts (user_id, concept_key, point_key, outcome, source, conn_id, err_sig, occurred_at, voided_at)
			VALUES ($1, $2, 'p', 'miss', 'mcp', NULLIF($3, ''), NULLIF($4, ''), $5, $6)`,
			user, concept, conn, sig, now.AddDate(0, 0, -daysAgo), v); err != nil {
			t.Fatalf("seed attempt: %v", err)
		}
	}

	miss(u, "go/chan", "deadlock", "s1", 1, false)
	miss(u, "go/chan", "deadlock", "s2", 2, false)
	miss(u, "go/chan", "leak", "s3", 3, false)

	miss(u, "go/sql", "n+1", "s1", 1, false)
	miss(u, "go/sql", "n+1", "s2", 1, false)
	miss(u, "go/sql", "n+1", "s3", 1, true)
	miss(u, "go/sql", "n+1", "s4", patternWindowDays+5, false)

	for i := range 3 {
		miss(u, "zz/english", "Update all of this in MindForge.", "", i+1, false)
	}
	miss(u, "zz/english", "articles", "", 1, false)
	miss(u, "zz/english", "articles", "", 2, false)

	miss(other, "rust/borrow", "move", "x1", 1, false)
	miss(other, "rust/borrow", "move", "x2", 1, false)
	miss(other, "rust/borrow", "move", "x3", 1, false)

	state := func(user, cluster string, ref, daysAgo int) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref, last_seen_at)
			VALUES ($1, $2, 'p', 'l', $3, $4, $5)`, user, cluster+"/c", cluster, ref, now.AddDate(0, 0, -daysAgo)); err != nil {
			t.Fatalf("seed state: %v", err)
		}
	}
	state(u, "active", 1, 2)
	state(u, "idle", 2, 10)
	state(u, "ancient", 3, idleMaxDays+10)

	for range 2 {
		if err := svc.RefreshPatterns(ctx, u, now); err != nil {
			t.Fatalf("refresh: %v", err)
		}
	}
	p, err := svc.Patterns(ctx, u)
	if err != nil {
		t.Fatalf("patterns: %v", err)
	}
	if len(p.RecurringErrors) != 3 || p.RecurringErrors[0] != (RecurringError{Concept: "go/chan", Sig: "deadlock", N: 2}) ||
		p.RecurringErrors[2] != (RecurringError{Concept: "zz/english", Sig: "articles", N: 2}) {
		t.Errorf("recurring errors: %+v", p.RecurringErrors)
	}
	if !slices.Equal(p.RepeatMisses, []RepeatMiss{{Concept: "go/chan", Sessions: 3}}) {
		t.Errorf("repeat misses: %+v", p.RepeatMisses)
	}
	if len(p.IdleSubjects) != 1 || p.IdleSubjects[0].Subject != "idle" || p.IdleSubjects[0].Days != 10 {
		t.Errorf("idle subjects: %+v", p.IdleSubjects)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM user_learning_patterns WHERE user_id = $1`, u).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("rerun must keep one row: %d %v", rows, err)
	}
}

func TestContext_CapsPatterns(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "patterns-ctx")

	c, err := svc.Context(ctx, ContextRequest{UserID: u})
	if err != nil || c.Pat != nil {
		t.Fatalf("no snapshot must omit patterns: %+v %v", c.Pat, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_learning_patterns (user_id, patterns) VALUES ($1,
		'{"recurring_errors":[{"c":"a","sig":"x","n":2},{"c":"b","sig":"x","n":2},{"c":"c","sig":"x","n":2},{"c":"d","sig":"x","n":2}]}')`, u); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	if c, err = svc.Context(ctx, ContextRequest{UserID: u}); err != nil || c.Pat == nil {
		t.Fatalf("context: %+v %v", c.Pat, err)
	}
	if len(c.Pat.RecurringErrors) != contextPatternCap || c.Pat.RepeatMisses == nil || c.Pat.IdleSubjects == nil {
		t.Errorf("must cap lists and never be null: %+v", c.Pat)
	}
}
