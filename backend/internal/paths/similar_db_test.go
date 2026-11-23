package paths

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

// A near-identical title returns the existing path and creates nothing; another user is unaffected.
func TestCreatePathUniqueBlocksSimilarTitle(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "similar-block")
	other := seedRoadmapUser(t, ctx, repo, "similar-block-other")

	first, err := repo.CreatePathUnique(ctx, u, CreatePathRequest{Name: "Django ORM end to end"})
	if err != nil || !first.Created {
		t.Fatalf("first create = %+v, %v; want created", first, err)
	}
	dup, err := repo.CreatePathUnique(ctx, u, CreatePathRequest{Name: "Django ORM end-to-end"})
	if err != nil {
		t.Fatal(err)
	}
	if dup.Created || dup.ID != first.ID || len(dup.SimilarPaths) != 1 || dup.SimilarPaths[0].ID != first.ID {
		t.Fatalf("duplicate = created %v id %s similar %+v; want the existing path %s", dup.Created, dup.ID, dup.SimilarPaths, first.ID)
	}
	if !dup.IsMatchedExisting() {
		t.Fatal("blocked create must be marked as matched-existing so the action log never reverts it")
	}
	if res, err := repo.CreatePathUnique(ctx, other, CreatePathRequest{Name: "Django ORM end to end"}); err != nil || !res.Created {
		t.Fatalf("other user's create = %+v, %v; want created (matching is per user)", res, err)
	}
}

// force_new skips the check and creates a second path.
func TestCreatePathUniqueForceNewBypasses(t *testing.T) {
	repo := NewRepo(testdb.New(t))
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "similar-force")

	first, err := repo.CreatePathUnique(ctx, u, CreatePathRequest{Name: "Voice training for office speaking"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.CreatePathUnique(ctx, u, CreatePathRequest{Name: "Voice training for office speaking", ForceNew: true})
	if err != nil {
		t.Fatal(err)
	}
	if !second.Created || second.ID == first.ID || len(second.SimilarPaths) != 0 {
		t.Fatalf("force_new = created %v id %s similar %+v; want a new path", second.Created, second.ID, second.SimilarPaths)
	}
}
