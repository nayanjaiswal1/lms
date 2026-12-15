package knowledge

import (
	"context"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestAddSections_SnapsAndSkipsRepeats(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "sections")
	other := seedUser(t, pool, "sections-other")

	body := "A QuerySet is lazy: it hits the database only when you iterate, slice with a step, or call len on it."
	first, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Subject: "Django", Concept: "Django querysets",
		Sections: []Section{{Kind: "explanation", Title: "Laziness", Body: body}}})
	if err != nil || !slices.Equal(first.Added, []string{"Laziness"}) || first.Subject != "Django" {
		t.Fatalf("first: %+v %v", first, err)
	}

	second, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "Django/QuerySets", Sections: []Section{
		{Kind: "explanation", Title: "Laziness again", Body: body + " "},
		{Kind: "explanation", Title: "Laziness reworded", Body: "A QuerySet is lazy: it hits the database only when you iterate, slice with a step, or call len on it!"},
		{Kind: "gotcha", Title: "Caching", Body: "Once evaluated a QuerySet caches its rows; reuse it instead of re-querying."},
	}})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.Concept != "Django querysets" || second.Subject != "Django" || second.SkippedDuplicates != 2 ||
		!slices.Equal(second.Added, []string{"Caching"}) || len(second.Covered) != 2 {
		t.Fatalf("second must snap, keep the subject and skip repeats: %+v", second)
	}

	third, err := svc.AddSections(ctx, SectionsRequest{UserID: other, Concept: "Django querysets",
		Sections: []Section{{Kind: "explanation", Title: "Laziness", Body: body}}})
	if err != nil || len(third.Added) != 1 || third.Subject != "Django querysets" {
		t.Fatalf("other user: %+v %v", third, err)
	}
}

func TestContextTopic_ReturnsSections(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "topic")
	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "Django ORM",
		Sections: []Section{{Kind: "qa", Title: "select_related", Body: "select_related joins in SQL for foreign keys."}}}); err != nil {
		t.Fatalf("add: %v", err)
	}
	c, err := svc.Context(ctx, ContextRequest{UserID: u, Topic: "django/ORM"})
	if err != nil {
		t.Fatalf("context: %v", err)
	}
	if c.Topic == nil || c.Topic.C != "Django ORM" || !slices.Equal(c.Topic.Sec, []string{"select_related"}) || c.Empty {
		t.Fatalf("topic: %+v", c)
	}
}

func TestAddSections_Validates(t *testing.T) {
	svc := NewService(nil)
	_, err := svc.AddSections(context.Background(), SectionsRequest{UserID: "u", Concept: "c", Sections: []Section{{Kind: "essay", Title: "t", Body: "b"}}})
	if err == nil {
		t.Fatal("unknown kind must be rejected before any DB call")
	}
}

func TestAddSections_ExactSkipsSnapping(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "exact")
	sec := []Section{{Kind: "explanation", Title: "T", Body: "Querysets are lazy."}}
	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "Django querysets", Sections: sec}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	res, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "Django/QuerySets", Exact: true, Sections: sec})
	if err != nil || res.Concept != "Django/QuerySets" {
		t.Fatalf("an exact key must be kept as typed: %+v %v", res, err)
	}
}
