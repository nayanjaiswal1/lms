package activity

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestList_CollapsesRepeatsWithinWindow(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	var userID, orgID, cardID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('feed@`+testdomain.Domain+`', 'Feed') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('feed-org', 'Feed Org') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO srs_items (user_id, front, back, source_type) VALUES ($1, 'f', 'b', 'manual') RETURNING id`,
		userID).Scan(&cardID); err != nil {
		t.Fatalf("seed card: %v", err)
	}
	now := time.Now().UTC()
	for _, at := range []time.Time{now.Add(-time.Minute), now.Add(-2 * time.Minute), now.Add(-3 * time.Minute), now.Add(-3 * time.Hour)} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, completed_at) VALUES ($1, 'srs_item', $2, $3::timestamptz::date, $3)`,
			userID, cardID, at); err != nil {
			t.Fatalf("seed review: %v", err)
		}
	}

	entries, err := repo.List(ctx, userID, orgID, time.UTC, nil, "", 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 2 || entries[0].Count != 3 || entries[1].Count != 1 {
		t.Fatalf("entries = %+v, want a row of 3 then a row of 1", entries)
	}

	first, err := repo.List(ctx, userID, orgID, time.UTC, nil, "", 1)
	if err != nil || len(first) != 1 {
		t.Fatalf("first page: %v %+v", err, first)
	}
	second, err := repo.List(ctx, userID, orgID, time.UTC, &first[0].OccurredAt, first[0].Key, 10)
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if len(second) != 1 || second[0].Count != 1 {
		t.Fatalf("second page = %+v, want only the older single review", second)
	}
}
