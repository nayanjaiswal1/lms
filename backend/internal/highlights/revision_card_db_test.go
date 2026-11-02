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
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM srs_cards WHERE annotation_id = $1`, h.ID).Scan(&n); err != nil {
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
