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

	first, err := svc.Days(ctx, u, DaysFilter{Limit: 2})
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if len(first.Days) != 2 || first.Days[0].Date != "2026-03-10" || len(first.Days[1].Items) != 2 || first.Days[1].Date != "2026-03-05" || first.NextBefore != "2026-03-05" {
		t.Fatalf("first page must hold the creation day for undated sections, then the entry day with both entries: %+v", first)
	}

	next, err := svc.Days(ctx, u, DaysFilter{Before: first.NextBefore, Limit: 2})
	if err != nil || len(next.Days) != 1 || next.Days[0].Date != "2026-03-01" || next.NextBefore != "" {
		t.Fatalf("second page must end the list: %+v %v", next, err)
	}

	if _, err := svc.Days(ctx, u, DaysFilter{Before: "tomorrow", Limit: 2}); err == nil {
		t.Fatal("a malformed before date must be rejected")
	}
}

func TestDays_FiltersByTypeSubjectConceptAndText(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "days-filter")

	if _, err := pool.Exec(ctx,
		`INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, source, entry_date)
		 VALUES ($1, 'Go', 'go/maps', 'session', 'Maps grow', 'buckets double', 'fp-1', 'journal', '2026-03-05'),
		        ($1, 'SQL', 'sql/joins', 'session', 'Joins', 'left join keeps rows', 'fp-2', 'mcp', '2026-03-05')`, u); err != nil {
		t.Fatalf("insert notes: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO tasks (user_id, title, status, category, completed_at)
		 VALUES ($1, 'Ship release', 'done', 'Work', '2026-03-05 10:00:00+00'), ($1, 'Still open', 'inbox', 'Work', NULL)`, u); err != nil {
		t.Fatalf("insert tasks: %v", err)
	}

	titles := func(f DaysFilter) []string {
		t.Helper()
		page, err := svc.Days(ctx, u, f)
		if err != nil {
			t.Fatalf("days %+v: %v", f, err)
		}
		out := []string{}
		for _, d := range page.Days {
			for _, it := range d.Items {
				out = append(out, it.Type+":"+it.Title)
			}
		}
		return out
	}

	if got := titles(DaysFilter{}); len(got) != 2 {
		t.Fatalf("default types are notes, paths and courses, so done tasks stay out: %v", got)
	}
	if got := titles(DaysFilter{Types: []string{"note", "task"}}); len(got) != 3 {
		t.Fatalf("asking for tasks adds only the done one: %v", got)
	}
	if got := titles(DaysFilter{Types: []string{"note", "task"}, Subject: "Go"}); len(got) != 1 || got[0] != "note:Maps grow" {
		t.Fatalf("subject filter: %v", got)
	}
	if got := titles(DaysFilter{Concept: "sql/joins"}); len(got) != 1 || got[0] != "note:Joins" {
		t.Fatalf("concept filter: %v", got)
	}
	if got := titles(DaysFilter{Types: []string{"note", "task"}, Query: "DOUBLE"}); len(got) != 1 || got[0] != "note:Maps grow" {
		t.Fatalf("text search matches the body, ignoring case: %v", got)
	}
	page, _ := svc.Days(ctx, u, DaysFilter{})
	for _, it := range page.Days[0].Items {
		if it.Editable != (it.Title == "Maps grow") {
			t.Fatalf("only journal notes are editable: %+v", it)
		}
	}
	if _, err := svc.Days(ctx, u, DaysFilter{Types: []string{"bogus"}}); err == nil {
		t.Fatal("an unknown type must be rejected")
	}
}

func TestDays_ListsPointsOnTheDayTheyWereFirstSeen(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u := seedUser(t, pool, "days-points")

	if _, err := pool.Exec(ctx,
		`INSERT INTO user_concept_state (user_id, concept_key, point_key, label, cluster_key, ref, status, last_seen_at, updated_at)
		 VALUES ($1, 'HTTP status codes', '503-no-ready-pod', '503: no ready pod', 'DevOps', 1, 'learning', '2026-03-05 10:00:00+00', '2026-03-09 10:00:00+00'),
		        ($1, 'HTTP status codes', 'hidden', 'Hidden point', 'DevOps', 2, 'suppressed', '2026-03-05 10:00:00+00', '2026-03-05 10:00:00+00')`, u); err != nil {
		t.Fatalf("insert points: %v", err)
	}

	page, err := svc.Days(ctx, u, DaysFilter{Types: []string{"question"}})
	if err != nil {
		t.Fatalf("days: %v", err)
	}
	if len(page.Days) != 1 || page.Days[0].Date != "2026-03-05" || len(page.Days[0].Items) != 1 {
		t.Fatalf("a point belongs to the day it was first seen and suppressed points stay out: %+v", page)
	}
	if it := page.Days[0].Items[0]; it.Title != "503: no ready pod" || it.Subject != "DevOps" || it.Concept != "HTTP status codes" {
		t.Fatalf("point item must carry its label, subject and concept: %+v", it)
	}
}
