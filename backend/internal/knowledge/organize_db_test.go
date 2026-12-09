package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestOrganize_MovesRenamesMergesAndKeepsHistory(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u, other := seedUser(t, pool, "org"), seedUser(t, pool, "orgother")
	add := func(concept, label string) int {
		res, err := svc.Record(ctx, RecordInput{UserID: u, Concept: concept, Point: label, Outcome: OutcomeMiss, Source: SourceMistake})
		if err != nil {
			t.Fatalf("record: %v", err)
		}
		return res.Point.Ref
	}
	a, b, c := add("Interview", "filler words"), add("English", "filler words"), add("Interview", "tense")

	if _, err := svc.Organize(ctx, other, []Move{{Ref: a, Concept: "x"}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user must not reach the point: %v", err)
	}
	got, err := svc.Organize(ctx, u, []Move{
		{Ref: b, Concept: "Speaking", Subject: "English"},
		{Ref: a, Concept: "Speaking"},
		{Ref: c, Concept: "Grammar", Subject: "English", Label: "past tense"},
	})
	if err != nil || got.Changed != 3 || got.Merged != 1 {
		t.Fatalf("organize: %+v %v", got, err)
	}
	nb, err := svc.Notebook(ctx, u, "")
	if err != nil || nb.Points != 2 || len(nb.Subjects) != 1 || len(nb.Subjects["English"]["Speaking"]) != 1 ||
		nb.Subjects["English"]["Grammar"][0][1] != "past tense" {
		t.Fatalf("notebook: %+v %v", nb, err)
	}
	var attempts, schedules int
	if err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM concept_attempts a JOIN user_concept_state s USING (user_id, concept_key, point_key) WHERE a.user_id = $1),
		(SELECT count(*) FROM srs_items i JOIN user_concept_state s ON s.user_id = i.user_id AND i.subject_id = s.concept_key || '/' || s.point_key WHERE i.user_id = $1)`,
		u).Scan(&attempts, &schedules); err != nil || attempts != 3 || schedules != 2 {
		t.Fatalf("history must follow: attempts=%d schedules=%d %v", attempts, schedules, err)
	}
}
