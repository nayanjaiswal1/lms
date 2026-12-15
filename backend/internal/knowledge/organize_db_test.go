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

func TestCopySuffixedLabelsSnapOnWriteAndMergeOnOrganize(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "twins")
	rec := func(concept, label string) int {
		res, err := svc.Record(ctx, RecordInput{UserID: u, Concept: concept, Cluster: "English", Point: label, Outcome: OutcomeMiss, Source: SourceMistake})
		if err != nil {
			t.Fatalf("record: %v", err)
		}
		return res.Point.Ref
	}
	first := rec("Grammar", "negation needs do/does/did")
	if again := rec("Grammar", "Negation needs do/does/did (2)"); again != first {
		t.Fatalf("a (2) copy of an existing point made a new point: %d vs %d", again, first)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref)
		VALUES ($1, 'Grammar', 'legacy-copy', 'negation needs do/does/did (3)', 'English', 99)`, u); err != nil {
		t.Fatal(err)
	}
	other := rec("Speaking", "negation needs do/does/did")
	nb, err := svc.Notebook(ctx, u, "")
	if err != nil || len(nb.Dupes) != 1 || len(nb.Dupes[0]) != 3 {
		t.Fatalf("notebook must flag the copies: %+v %v", nb.Dupes, err)
	}
	got, err := svc.Organize(ctx, u, []Move{
		{Ref: 99, Label: "negation needs do/does/did"},
		{Ref: other, Concept: "Grammar"},
	})
	if err != nil || got.Merged != 2 {
		t.Fatalf("organize must merge both copies: %+v %v", got, err)
	}
	nb, err = svc.Notebook(ctx, u, "")
	if err != nil || nb.Points != 1 || len(nb.Dupes) != 0 {
		t.Fatalf("after merge: %+v %v", nb, err)
	}
	var attempts int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM concept_attempts WHERE user_id = $1 AND concept_key = 'Grammar' AND point_key = (
		SELECT point_key FROM user_concept_state WHERE user_id = $1 AND ref = $2)`, u, first).Scan(&attempts); err != nil || attempts != 3 {
		t.Fatalf("history must follow the merge: %d %v", attempts, err)
	}
}

func TestEditRelabelOntoTwinMerges_AndNoteOnlyConceptsShow(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "relabeltwin")
	for _, l := range []string{"negation needs do", "grammar-negatives-with-do"} {
		if _, err := svc.Record(ctx, RecordInput{UserID: u, Concept: "Negation", Cluster: "English", Point: l, Outcome: OutcomeMiss, Source: SourceMistake}); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	if _, err := svc.Edit(ctx, u, []Edit{{Op: EditRelabel, Concept: "Negation", Point: "grammar-negatives-with-do", Label: "Negation needs do"}}); err != nil {
		t.Fatalf("relabel: %v", err)
	}
	nb, err := svc.Notebook(ctx, u, "English")
	if err != nil || nb.Points != 1 {
		t.Fatalf("relabel onto a twin must merge, got %+v %v", nb, err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint)
		VALUES ($1, 'English', 'Reading', 'session', 't', 'b', 'fp')`, u); err != nil {
		t.Fatalf("seed note: %v", err)
	}
	if nb, _ = svc.Notebook(ctx, u, "English"); nb.NoteOnly["Reading"] != 1 {
		t.Fatalf("note-only concept must show: %+v", nb.NoteOnly)
	}
	out, err := svc.NotebookOutline(ctx, u)
	if err != nil || len(out) != 1 || out[0].Points != 1 || out[0].Notes != 1 {
		t.Fatalf("outline must count notes: %+v %v", out, err)
	}
}
