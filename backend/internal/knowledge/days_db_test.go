package knowledge

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestDays_GroupsByLearningDayAndPages(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "days")
	other := seedUser(t, pool, "days-other")

	insert := func(user, title, date string) {
		t.Helper()
		if _, err := pool.Exec(ctx,
			`INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, source, entry_date, created_at)
			 VALUES ($1, 'Go', 'go/maps', 'session', $2, 'body ' || $2, 'fp-' || $2, 'journal', NULLIF($3, '')::date, '2026-03-10 23:30:00+00')`,
			user, title, date); err != nil {
			t.Fatalf("insert %s: %v", title, err)
		}
	}
	insert(u, "dated-a", "2026-03-05")
	insert(u, "dated-b", "2026-03-05")
	insert(u, "undated", "")
	insert(u, "oldest", "2026-03-01")
	insert(other, "not-mine", "2026-03-05")

	first, err := svc.Days(ctx, u, "", 2)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if len(first.Days) != 2 || first.Days[0].Date != "2026-03-10" || len(first.Days[1].Items) != 2 || first.Days[1].Date != "2026-03-05" || first.NextBefore != "2026-03-05" {
		t.Fatalf("first page must hold the creation day for undated sections, then the entry day with both entries: %+v", first)
	}

	next, err := svc.Days(ctx, u, first.NextBefore, 2)
	if err != nil || len(next.Days) != 1 || next.Days[0].Date != "2026-03-01" || next.NextBefore != "" {
		t.Fatalf("second page must end the list: %+v %v", next, err)
	}

	if _, err := svc.Days(ctx, u, "tomorrow", 2); err == nil {
		t.Fatal("a malformed before date must be rejected")
	}
}
