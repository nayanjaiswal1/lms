package knowledge

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

func TestLearner_BehaviorAndNotes(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "learner")
	now := time.Now().UTC()

	at := func(outcome, errType, conn string, ago time.Duration) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO concept_attempts (user_id, concept_key, point_key, outcome, source, conn_id, err_type, occurred_at)
			VALUES ($1, 'go/chan', 'p', $2, 'mcp', $3, NULLIF($4, ''), $5)`, u, outcome, conn, errType, now.Add(-ago)); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	at("hit", "", "s1", 60*time.Minute)
	at("hit", "", "s1", 40*time.Minute)
	at("miss", "forgot", "s1", 30*time.Minute)
	at("miss", "forgot", "s2", 30*time.Hour)
	at("miss", "syntax", "s2", 30*time.Hour-time.Minute)

	l, err := svc.Learner(ctx, u, now)
	if err != nil {
		t.Fatalf("learner: %v", err)
	}
	b := l.Behavior
	if b.HitRate == nil || *b.HitRate != 40 || b.TopErr != "forgot" || b.TopErrShare != 67 || b.ActiveDays < 1 || b.AvgSessMin == 0 {
		t.Errorf("behavior: %+v", b)
	}

	saved, err := svc.SetLearnerNotes(ctx, u, []string{" examples first ", ""})
	if err != nil || !slices.Equal(saved, []string{"examples first"}) {
		t.Fatalf("set notes: %v %v", saved, err)
	}
	if err := svc.RefreshPatterns(ctx, u, now); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if got, _ := svc.LearnerNotes(ctx, u); !slices.Equal(got, saved) {
		t.Errorf("notes lost on refresh: %v", got)
	}
	if _, err := svc.SetLearnerNotes(ctx, u, slices.Repeat([]string{"x"}, maxLearnerNotes+1)); err == nil {
		t.Error("expected cap error")
	}
}

func TestInsights(t *testing.T) {
	v := func(n int) *int { return &n }
	if got := insights(Behavior{}); len(got) != 0 {
		t.Errorf("no activity: %v", got)
	}
	got := insights(Behavior{ActiveDays: 12, HitRate: v(80), HitRate7d: v(60), AvgSessMin: 55, TopErr: ErrForgot, TopErrShare: 60})
	if len(got) != 3 {
		t.Errorf("want trend, long session, error advice: %v", got)
	}
	if got := insights(Behavior{ActiveDays: 12, TopErr: ErrForgot, TopErrShare: 30}); len(got) != 0 {
		t.Errorf("minor error share must not advise: %v", got)
	}
}
