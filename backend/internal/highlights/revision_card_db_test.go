package highlights

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Saving a highlight for revision creates exactly one card; un-saving removes
// the never-reviewed card again, and saving twice never duplicates it.
func TestToggleRevision_CreatesAndRemovesCard(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('hl@`+testdomain.Domain+`', 'HL') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	sourceID := "11111111-1111-1111-1111-111111111111"
	h, err := repo.Create(ctx, userID, "hash", CreateRequest{
		SourceType: SourceTypeWikiPage, SourceID: sourceID, SelectedText: "An index speeds up lookups.",
	})
	if err != nil {
		t.Fatalf("create highlight: %v", err)
	}

	cards := func() int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM srs_items WHERE annotation_id = $1`, h.ID).Scan(&n); err != nil {
			t.Fatalf("count cards: %v", err)
		}
		return n
	}
	toggle := func(save bool) {
		if _, _, err := repo.ToggleRevision(ctx, h.ID, userID, save, nil); err != nil {
			t.Fatalf("toggle(%v): %v", save, err)
		}
	}

	toggle(true)
	toggle(true)
	if n := cards(); n != 1 {
		t.Fatalf("after saving: %d cards, want 1", n)
	}
	toggle(false)
	if n := cards(); n != 0 {
		t.Fatalf("after un-saving: %d cards, want 0", n)
	}
}

// Re-highlighting the same passage (any case/whitespace) returns the stored
// highlight instead of adding a second one, and a repeat that asks for revision
// upgrades it with exactly one card.
func TestCreate_SamePassageIsIdempotent(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('hl-dup@`+testdomain.Domain+`', 'HL') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	req := CreateRequest{SourceType: SourceTypeWikiPage, SourceID: "11111111-1111-1111-1111-111111111111", SelectedText: "An index speeds up lookups."}
	first, err := repo.Create(ctx, userID, "h1", req)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	req.SelectedText = "  an INDEX speeds\nup lookups. "
	req.SaveForRevision = true
	second, err := repo.Create(ctx, userID, "h2", req)
	if err != nil {
		t.Fatalf("repeat create: %v", err)
	}
	if second.ID != first.ID || !second.SavedForRevision {
		t.Fatalf("repeat returned id=%s saved=%v, want id=%s saved=true", second.ID, second.SavedForRevision, first.ID)
	}
	var highlights, cards int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM learning_annotations WHERE user_id = $1`, userID).Scan(&highlights); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM srs_items WHERE annotation_id = $1`, first.ID).Scan(&cards); err != nil {
		t.Fatal(err)
	}
	if highlights != 1 || cards != 1 {
		t.Fatalf("got %d highlights, %d cards; want 1, 1", highlights, cards)
	}
}
