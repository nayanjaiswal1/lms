package knowledge

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestEditSections_CollisionRollsBackAndTenantScoped(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "edit")
	other := seedUser(t, pool, "edit-other")

	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "django/orm", Sections: []Section{
		{Kind: "explanation", Title: "A", Body: "select_related follows foreign keys with a SQL join."},
		{Kind: "gotcha", Title: "B", Body: "prefetch_related runs a second query and joins in Python."},
	}}); err != nil {
		t.Fatalf("add: %v", err)
	}
	secs, err := svc.repo.sections(ctx, pool, u, "django/orm")
	if err != nil || len(secs) != 2 {
		t.Fatalf("sections: %v %v", secs, err)
	}
	a, b := secs[0], secs[1]

	// Reorder plus an edit that copies the other section's body: the whole batch rolls back.
	dup := b.Body
	_, err = svc.EditSections(ctx, u, "django/orm", SectionsEdit{
		Edits: []SectionPatch{{ID: a.ID, Body: &dup}},
		Order: []string{b.ID, a.ID},
	})
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	after, _ := svc.repo.sections(ctx, pool, u, "django/orm")
	if after[0].ID != a.ID || after[0].Body != a.Body {
		t.Fatalf("batch must roll back: %+v", after)
	}

	// A valid reorder sticks.
	got, err := svc.EditSections(ctx, u, "django/orm", SectionsEdit{Order: []string{b.ID, a.ID}})
	if err != nil || !slices.Equal([]string{got[0].ID, got[1].ID}, []string{b.ID, a.ID}) {
		t.Fatalf("reorder: %+v %v", got, err)
	}

	// Another learner cannot edit or delete this learner's section.
	title := "x"
	if _, err := svc.EditSections(ctx, other, "django/orm", SectionsEdit{Edits: []SectionPatch{{ID: a.ID, Title: &title}}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other edit: %v", err)
	}
	if err := svc.DeleteSection(ctx, other, "django/orm", a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other delete: %v", err)
	}
}

func TestEditSections_OwnerEditMayResembleSibling(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "near")
	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "django/orm", Sections: []Section{
		{Kind: "explanation", Title: "A", Body: "select_related follows foreign keys with a SQL join."},
		{Kind: "gotcha", Title: "B", Body: "prefetch_related runs a second query and joins in Python."},
	}}); err != nil {
		t.Fatalf("add: %v", err)
	}
	secs, _ := svc.repo.sections(ctx, pool, u, "django/orm")
	near := "prefetch_related runs a second query and joins in Python!"
	if _, err := svc.EditSections(ctx, u, "django/orm", SectionsEdit{Edits: []SectionPatch{{ID: secs[0].ID, Body: &near}}}); err != nil {
		t.Fatalf("a near-copy edit must be allowed: %v", err)
	}
}

func TestConcepts_OneRowPerConceptAcrossClusters(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "clusters")
	for i, cluster := range []string{"Go", "Backend"} {
		if _, err := pool.Exec(ctx, `INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref)
			VALUES ($1, 'go/channels', $2, $2, $3, $4)`, u, "p"+cluster, cluster, i+1); err != nil {
			t.Fatalf("seed point: %v", err)
		}
	}
	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "go/channels", Exact: true,
		Sections: []Section{{Kind: "explanation", Title: "T", Body: "Channels pass values between goroutines."}}}); err != nil {
		t.Fatalf("add: %v", err)
	}
	page, err := svc.Concepts(ctx, u, "", "", "", 50)
	if err != nil || len(page.Items) != 1 || page.Items[0].SectionCount != 1 || page.Items[0].Subject != "Go" {
		t.Fatalf("want one concept row with one section under Go: %+v %v", page.Items, err)
	}
	subs, err := svc.Subjects(ctx, u, "", 50)
	if err != nil || len(subs.Items) != 1 || subs.Items[0].ConceptCount != 1 {
		t.Fatalf("subjects must count the concept once: %+v %v", subs.Items, err)
	}
}

func TestRecordBatch_FailureLeavesNothingSaved(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "batch-atomic")

	items := []BatchItem{
		{Concept: "go/maps", Label: "nil map write", Outcome: OutcomeMiss},
		{Concept: "go/maps", Label: "!!!", Outcome: OutcomeMiss}, // no letters or digits: rejected mid-batch
	}
	if _, err := svc.RecordBatch(ctx, u, "", "", "atomic-key", items); err == nil {
		t.Fatal("batch with a bad second item must fail")
	}
	var live int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM concept_attempts WHERE user_id = $1 AND voided_at IS NULL`, u).Scan(&live); err != nil || live != 0 {
		t.Fatalf("a failed batch must leave no live attempt: %d %v", live, err)
	}
}
