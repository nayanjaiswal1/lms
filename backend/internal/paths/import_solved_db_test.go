package paths

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// TestMarkSolved: an import marks new and todo topics done (a recent dated solve on the default
// schedule, an old or undated one as "no revision needed") and never touches progress made here.
func TestMarkSolved(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('import@`+testdomain.Domain+`', 'I') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	mine := now.Add(-30 * 24 * time.Hour)
	done, todo := "done", "todo"
	if _, err := repo.PatchProgress(ctx, userID, "mine-done", ProgressPatch{Status: &done, RevisionAt: &mine}); err != nil {
		t.Fatalf("seed done: %v", err)
	}
	if _, err := repo.PatchProgress(ctx, userID, "was-todo", ProgressPatch{Status: &todo}); err != nil {
		t.Fatalf("seed todo: %v", err)
	}

	recent, old := now.Add(-2*24*time.Hour), now.Add(-60*24*time.Hour)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	marked, err := MarkSolved(ctx, tx, userID, []ExternalSolve{
		{TopicTag: "recent", SolvedAt: &recent},
		{TopicTag: "recent"}, // duplicate: first copy wins
		{TopicTag: "old", SolvedAt: &old},
		{TopicTag: "undated"},
		{TopicTag: "was-todo"},
		{TopicTag: "mine-done", SolvedAt: &recent},
	}, now)
	if err != nil {
		t.Fatalf("mark solved: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if marked != 4 {
		t.Fatalf("marked = %d, want 4", marked)
	}

	wantDue := recent.AddDate(0, 0, DefaultRevisionIntervals()[0])
	for tag, want := range map[string]struct {
		solved     time.Time
		due        *time.Time
		noRevision bool
	}{
		"recent":    {recent, &wantDue, false},
		"old":       {now, nil, true},
		"undated":   {now, nil, true},
		"was-todo":  {now, nil, true},
		"mine-done": {mine, &mine, false}, // untouched: still the user's own revision date
	} {
		it, err := loadProgress(ctx, pool, userID, tag)
		if err != nil {
			t.Fatalf("%s: %v", tag, err)
		}
		if tag == "mine-done" {
			if it.RevisionAt == nil || !it.RevisionAt.Equal(mine) {
				t.Errorf("%s: revision_at = %v, want %v (import must not re-date it)", tag, it.RevisionAt, mine)
			}
			continue
		}
		if it.Status != "done" || it.SolvedAt == nil || !it.SolvedAt.Equal(want.solved) || it.NoRevision != want.noRevision ||
			(want.due == nil) != (it.RevisionAt == nil) || (want.due != nil && !it.RevisionAt.Equal(*want.due)) {
			t.Errorf("%s = status %s solved %v due %v no_revision %v, want solved %v due %v no_revision %v",
				tag, it.Status, it.SolvedAt, it.RevisionAt, it.NoRevision, want.solved, want.due, want.noRevision)
		}
	}
}
