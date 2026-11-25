package knowledge

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/testdb"
)

func TestLinkConcept_SnapsDedupesAndScopesToUser(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "links")
	other := seedUser(t, pool, "links-other")

	if _, err := svc.AddSections(ctx, SectionsRequest{UserID: u, Concept: "django/querysets",
		Sections: []Section{{Kind: "explanation", Title: "Lazy", Body: "A QuerySet is lazy until you iterate it."}}}); err != nil {
		t.Fatal(err)
	}
	ref := uuid.NewString()
	first, err := svc.LinkConcept(ctx, LinkRequest{UserID: u, Concept: "Django/QuerySets", RefType: "module", RefID: ref})
	if err != nil || first.Concept != "django/querysets" {
		t.Fatalf("must snap onto the existing concept: %+v %v", first, err)
	}
	if _, err := svc.LinkConcept(ctx, LinkRequest{UserID: u, Concept: "django/querysets", RefType: "module", RefID: ref}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.LinksFor(ctx, u, "django/querysets", 0, 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("relinking must not duplicate: %+v %v", got, err)
	}
	if theirs, _ := svc.LinksFor(ctx, other, "django/querysets", 0, 0); theirs == nil || len(theirs) != 0 {
		t.Fatalf("another learner must see an empty, non-nil list: %#v", theirs)
	}
	if _, err := svc.LinkConcept(ctx, LinkRequest{UserID: u, Concept: "x", RefType: "bogus", RefID: ref}); err == nil {
		t.Fatal("unknown ref_type must be rejected")
	}
}
