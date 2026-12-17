package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestRestructure_MergeThenUndoRestoresEverything(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u, other := seedUser(t, pool, "rs"), seedUser(t, pool, "rsother")
	rec := func(subject, concept, label string) {
		if _, err := svc.Record(ctx, RecordInput{UserID: u, Cluster: subject, Concept: concept, Point: label, Outcome: OutcomeMiss, Source: SourceMistake}); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	rec("English", "Tenses", "past")
	rec("English", "Tenses", "future")
	rec("English", "Grammar", "past")
	counts := func() (pts, att, srs, items int) {
		if err := pool.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM user_concept_state WHERE user_id = $1),
			(SELECT count(*) FROM concept_attempts WHERE user_id = $1),
			(SELECT count(*) FROM srs_items WHERE user_id = $1),
			(SELECT count(*) FROM path_items WHERE path_id = `+learnPathID+`)`, u).Scan(&pts, &att, &srs, &items); err != nil {
			t.Fatalf("counts: %v", err)
		}
		return
	}
	p0, a0, s0, i0 := counts()

	if _, err := svc.Restructure(ctx, other, Restructure{Op: OpRenameTopic, Topic: "Tenses", ToTopic: "Grammar"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user must not reach the topic: %v", err)
	}
	got, err := svc.Restructure(ctx, u, Restructure{Op: OpRenameTopic, Topic: "Tenses", ToTopic: "Grammar"})
	if err != nil || got.Merged != 1 {
		t.Fatalf("merge: %+v %v", got, err)
	}
	if p, a, _, i := counts(); p != 2 || a != a0 || i != i0-1 {
		t.Fatalf("after merge points=%d attempts=%d items=%d", p, a, i)
	}
	if _, err := svc.UndoRestructure(ctx, u); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if p, a, s, i := counts(); p != p0 || a != a0 || s != s0 || i != i0 {
		t.Fatalf("undo must restore: points %d/%d attempts %d/%d srs %d/%d items %d/%d", p, p0, a, a0, s, s0, i, i0)
	}
	if _, err := svc.UndoRestructure(ctx, u); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a second undo has nothing left: %v", err)
	}
}

func TestRestructure_RenameSubjectDeleteTopic(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "rs2")
	if _, err := svc.Record(ctx, RecordInput{UserID: u, Cluster: "Eng", Concept: "Tenses", Point: "past", Outcome: OutcomeMiss, Source: SourceMistake}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Restructure(ctx, u, Restructure{Op: OpRenameSubject, Subject: "Eng", ToSubject: "English"}); err != nil {
		t.Fatal(err)
	}
	nb, _ := svc.Notebook(ctx, u, "English")
	if nb.Points != 1 {
		t.Fatalf("subject rename: %+v", nb)
	}
	if _, err := svc.Restructure(ctx, u, Restructure{Op: OpDeleteTopic, Topic: "Tenses"}); err != nil {
		t.Fatal(err)
	}
	if nb, _ = svc.Notebook(ctx, u, ""); nb.Points != 0 {
		t.Fatalf("delete: %+v", nb)
	}
	if _, err := svc.UndoRestructure(ctx, u); err != nil {
		t.Fatal(err)
	}
	if nb, _ = svc.Notebook(ctx, u, "English"); nb.Points != 1 {
		t.Fatalf("undo delete: %+v", nb)
	}
}

// "_" is a LIKE wildcard: deleting binary_search must not delete binary-search SRS items.
func TestRestructure_DeleteTopicKeepsLookalikeSRS(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "rs3")
	for _, c := range []string{"binary_search", "binary-search", "binary_search/II"} {
		if _, err := svc.Record(ctx, RecordInput{UserID: u, Cluster: "DSA", Concept: c, Point: "mid", Outcome: OutcomeMiss, Source: SourceMistake}); err != nil {
			t.Fatal(err)
		}
	}
	count := func(prefix string) (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM srs_items WHERE user_id = $1 AND starts_with(subject_id, $2)`, u, prefix).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}
	if count("binary_search/") == 0 || count("binary-search/") == 0 {
		t.Fatalf("Record must create SRS items for both topics: underscore=%d hyphen=%d", count("binary_search/"), count("binary-search/"))
	}
	if _, err := svc.Restructure(ctx, u, Restructure{Op: OpDeleteTopic, Topic: "binary_search"}); err != nil {
		t.Fatal(err)
	}
	if count("binary_search/mid") != 0 || count("binary-search/") == 0 || count("binary_search/II/") == 0 {
		t.Fatalf("srs after delete: deleted=%d hyphen=%d nested=%d", count("binary_search/mid"), count("binary-search/"), count("binary_search/II/"))
	}
}
