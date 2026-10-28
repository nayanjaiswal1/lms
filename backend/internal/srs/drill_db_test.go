package srs

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// GetDueCards ranks a card with repeated failed reviews above an equally
// overdue clean card, excludes cards not yet due, and is not capped.
func TestGetDueCards_RanksLapsesUncapped(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('drill@`+testdomain.Domain+`', 'Drill') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	seed := func(front, due string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO srs_cards (user_id, front, back, source_type, due_date)
			 VALUES ($1, $2, 'b', 'manual', $3::date) RETURNING id`, userID, front, due).Scan(&id); err != nil {
			t.Fatalf("seed card %s: %v", front, err)
		}
		return id
	}
	clean := seed("clean", "2000-01-01")
	weak := seed("weak", "2000-01-01")
	future := seed("future", "2999-01-01")
	for i := 0; i < 2; i++ {
		if _, err := pool.Exec(ctx,
			`INSERT INTO srs_reviews (card_id, user_id, quality, interval_days, ease_factor) VALUES ($1, $2, 0, 1, 2.5)`,
			weak, userID); err != nil {
			t.Fatalf("seed review: %v", err)
		}
	}

	cards, err := repo.GetDueCards(ctx, userID)
	if err != nil {
		t.Fatalf("GetDueCards: %v", err)
	}
	if len(cards) != 2 || cards[0].ID != weak || cards[1].ID != clean || cards[0].Lapses != 2 {
		t.Fatalf("got %+v, want [weak(lapses=2), clean] and no future card %s", cards, future)
	}

	for i := 0; i < 25; i++ {
		seed("extra", "2000-01-01")
	}
	cards, err = repo.GetDueCards(ctx, userID)
	if err != nil {
		t.Fatalf("GetDueCards (uncapped): %v", err)
	}
	if len(cards) != 27 {
		t.Fatalf("len = %d, want all 27 due cards", len(cards))
	}
}
