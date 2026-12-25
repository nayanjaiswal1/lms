package paths

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

func TestSharedStartAndCohortHidesSmallGroups(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	owner := seedRoadmapUser(t, ctx, repo, "cohort-owner")
	path, err := repo.CreatePath(ctx, owner, "cohort-path", CreatePathRequest{Name: "Together"})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)
	public := true
	if path, err = repo.UpdatePath(ctx, path.ID, UpdatePathRequest{IsPublic: &public, SharedStartOn: &start}); err != nil {
		t.Fatal(err)
	}
	if path.SharedStartOn == nil || *path.SharedStartOn != start {
		t.Fatalf("shared start = %v, want %s", path.SharedStartOn, start)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_key, day_offset) VALUES ($1, 'One', 'cohort-one', 0), ($1, 'Later', 'cohort-later', 30)`, path.ID); err != nil {
		t.Fatal(err)
	}
	var first string
	for i := range cohortMinPeople {
		user := seedRoadmapUser(t, ctx, repo, fmt.Sprintf("cohort-%d", i))
		if first == "" {
			first = user
		}
		if err := repo.Subscribe(ctx, user, path.ID); err != nil {
			t.Fatal(err)
		}
		got, err := repo.Cohort(ctx, first, path.ID)
		if err != nil {
			t.Fatal(err)
		}
		if i < cohortMinPeople-1 && (got.People != 0 || len(got.Days) != 0) {
			t.Fatalf("a group of %d is shown: %+v", i+1, got)
		}
		if i == cohortMinPeople-1 && (got.People != cohortMinPeople || len(got.Days) != 1 || got.Days[0] != (CohortDay{Day: 1})) {
			t.Fatalf("full group = %+v, want day 1 only, nobody finished", got)
		}
	}
	if _, err := repo.Cohort(ctx, seedRoadmapUser(t, ctx, repo, "cohort-outsider"), path.ID); err != ErrNotFound {
		t.Fatalf("outsider got %v, want ErrNotFound", err)
	}
}
