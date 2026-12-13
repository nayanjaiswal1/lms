package knowledge

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestLearnWithAIPath_FollowsNotebookTopics(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "lwa")
	other := seedUser(t, pool, "lwa-other")

	add := func(user, subject, concept, title string) {
		t.Helper()
		if _, err := svc.AddSections(ctx, SectionsRequest{
			UserID: user, Subject: subject, Concept: concept, Exact: true,
			Sections: []Section{{Kind: "session", Title: title, Body: "body " + title}},
		}); err != nil {
			t.Fatalf("add %s: %v", title, err)
		}
	}
	add(u, "Go", "go-maps", "a")
	add(u, "Go", "go-maps", "b")
	add(u, "SQL", "sql-joins", "c")
	add(other, "Go", "go-maps", "d")

	var paths, items, groups int
	if err := pool.QueryRow(ctx,
		`SELECT count(DISTINCT p.id), count(i.id), count(DISTINCT i.group_path)
		   FROM paths p JOIN user_paths up ON up.path_id = p.id AND up.user_id = $1
		   JOIN path_items i ON i.path_id = p.id WHERE p.category = 'learn-with-ai'`, u).Scan(&paths, &items, &groups); err != nil {
		t.Fatal(err)
	}
	if paths != 1 || items != 2 || groups != 2 {
		t.Fatalf("paths=%d items=%d groups=%d, want 1/2/2", paths, items, groups)
	}
	d, err := svc.Concept(ctx, u, "go-maps")
	if err != nil || len(d.Paths) != 1 || d.Paths[0].Name != "Learn with AI" {
		t.Fatalf("concept paths: %+v err=%v", d.Paths, err)
	}
}
