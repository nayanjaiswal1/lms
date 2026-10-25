package paths

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/presence"
	"github.com/mindforge/backend/internal/testdb"
)

// The public predicate admits a public system list and nothing else made of lists (a private system list, a
// user-made list flagged public); a list's items come back in order with their category as the group.
func TestPresencePublicSystemLists(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var owner string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('list-public@example.test', 'L') RETURNING id`).Scan(&owner); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	for _, p := range []struct {
		slug           string
		system, public bool
	}{{"t-open-list", true, true}, {"t-closed-list", true, false}, {"t-user-list", false, true}} {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO paths (name, slug, is_system, is_public, created_by) VALUES ($1, $1, $2, $3, $4) RETURNING id`,
			p.slug, p.system, p.public, owner).Scan(&id); err != nil {
			t.Fatalf("seed list: %v", err)
		}
		for i, c := range []string{"Arrays", "Hashing"} {
			if _, err := pool.Exec(ctx,
				`INSERT INTO path_items (path_id, title, topic_tag, category, order_index) VALUES ($1, $2, $3, $4, $5)`,
				id, "q"+c, p.slug+"-"+c, c, i); err != nil {
				t.Fatalf("seed item: %v", err)
			}
		}
	}
	k := NewPresenceKind(pool)

	for _, slug := range []string{"t-closed-list", "t-user-list"} {
		if _, err := k.Resolve(ctx, slug); !errors.Is(err, presence.ErrNotFound) {
			t.Errorf("Resolve(%s) = %v, want not found", slug, err)
		}
	}
	d, err := k.Detail(ctx, "t-open-list")
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if len(d.Items) != 2 || d.Items[1].Position != 2 || d.Items[1].Group != "Hashing" || d.Items[1].Ref != "t-open-list-Hashing" {
		t.Errorf("items = %+v, want 2 ordered items with category as group", d.Items)
	}
}
