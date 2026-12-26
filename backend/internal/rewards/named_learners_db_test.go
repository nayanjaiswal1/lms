package rewards

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestHideIdentities_ShowsOnlyLearnersWhoOptedIn(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	seed := func(name, prefs string, public bool) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
			name+"@"+testdomain.Domain, name).Scan(&id); err != nil {
			t.Fatalf("seed user %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO user_profiles (user_id, profile_slug, public_enabled, ui_prefs) VALUES ($1, $2, $3, $4::jsonb)`,
			id, name+"-slug", public, prefs); err != nil {
			t.Fatalf("seed profile %s: %v", name, err)
		}
		return id
	}
	ids := []string{
		seed("untouched", `{}`, true),
		seed("declined", `{"leaderboard_name":"off"}`, true),
		seed("shown", `{"leaderboard_name":"on"}`, true),
		seed("private", `{"leaderboard_name":"on"}`, false),
	}
	entries := make([]LeaderboardEntry, len(ids))
	for i, id := range ids {
		entries[i] = LeaderboardEntry{Rank: i + 1, UserID: id, Name: "real name"}
	}

	got, err := NewService(NewRepo(pool, nil)).HideIdentities(ctx, entries, "someone-else")
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ name, slug string }{{"Learner", ""}, {"Learner", ""}, {"shown", "shown-slug"}, {"private", ""}}
	for i, w := range want {
		if got[i].Name != w.name || got[i].ProfileSlug != w.slug || got[i].UserID == ids[i] {
			t.Errorf("entry %d = %+v, want name %q slug %q and no real id", i, got[i], w.name, w.slug)
		}
	}
}
