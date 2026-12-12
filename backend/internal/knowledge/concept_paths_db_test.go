package knowledge

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestConcept_ListsFollowedPathsAndKeepsPathOnlyTopics(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "cp")
	other := seedUser(t, pool, "cp-other")

	var path string
	if err := pool.QueryRow(ctx, `INSERT INTO paths (name, slug) VALUES ('Graphs', 'graphs-cp') RETURNING id::text`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO path_items (path_id, title, topic_tag) VALUES ($1, 'BFS basics', 'bfs-cp')`,
		`INSERT INTO path_items (path_id, title, topic_tag) VALUES ($1, 'DFS basics', 'dfs-cp')`,
	} {
		if _, err := pool.Exec(ctx, q, path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_paths (user_id, path_id) VALUES ($1, $2)`, u, path); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at) VALUES ($1, 'bfs-cp', 'done', now())`, u); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO path_item_acks (user_id, path_id, topic_tag) VALUES ($1, $2, 'bfs-cp')`, u, path); err != nil {
		t.Fatal(err)
	}

	bfs, err := svc.Concept(ctx, u, "bfs-cp")
	if err != nil || len(bfs.Paths) != 1 || !bfs.Paths[0].Done || bfs.Paths[0].Name != "Graphs" || bfs.Subject != "Graphs" {
		t.Fatalf("done path-only topic: %+v err=%v", bfs, err)
	}
	dfs, err := svc.Concept(ctx, u, "dfs-cp")
	if err != nil || len(dfs.Paths) != 1 || dfs.Paths[0].Done {
		t.Fatalf("open path item: %+v err=%v", dfs, err)
	}
	if _, err := svc.Concept(ctx, other, "bfs-cp"); err != ErrNotFound {
		t.Fatalf("unfollowed path must not leak: %v", err)
	}
}
