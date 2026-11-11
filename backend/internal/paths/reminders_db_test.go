package paths

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

func TestValidRemindTime(t *testing.T) {
	for in, want := range map[string]bool{
		"08:00": true, "00:00": true, "23:59": true,
		"24:00": false, "8:00": false, "08:60": false, "08:00:00": false, "": false, "abc": false,
	} {
		if got := ValidRemindTime(in); got != want {
			t.Errorf("ValidRemindTime(%q) = %v, want %v", in, got, want)
		}
	}
}

// Only the chosen local hour fires; an unfinished day pauses the path with calm copy and no carried count; a second
// pass the same day, a pass with everything done and a pause of pathReminderPauseDays send nothing more.
func TestPathReminders(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	svc := NewReminders(pool, testNotifications(pool), func(string) string { return "https://x.test/u" })
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "remind")
	var org string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('remind-org', 'Remind Org') RETURNING id`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, org, u); err != nil {
		t.Fatal(err)
	}
	p := newList(t, ctx, repo, u, "remind-list")
	var tags []string
	for i, off := range []int{0, 2, 5} {
		off := off
		it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: string(rune('a' + i)), DayOffset: &off})
		if err != nil {
			t.Fatal(err)
		}
		tags = append(tags, it.TopicTag)
	}
	if err := repo.SetStartedOn(ctx, u, p.ID, "2026-03-08"); err != nil {
		t.Fatal(err)
	}
	at := "08:00"
	if err := repo.SetRemindTime(ctx, u, p.ID, &at); err != nil {
		t.Fatal(err)
	}
	count := func() (n int) {
		_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND type = $2`, u, NotifTypePathReminder).Scan(&n)
		return n
	}
	run := func(now string) int {
		ts, _ := time.Parse(time.RFC3339, now)
		n, err := svc.Run(ctx, ts)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	if run("2026-03-10T09:05:00Z") != 0 || count() != 0 {
		t.Fatal("reminder fired outside the chosen hour")
	}
	if run("2026-03-10T08:05:00Z") != 1 || count() != 1 {
		t.Fatalf("want one reminder, got %d", count())
	}
	var title, body string
	if err := pool.QueryRow(ctx, `SELECT title, body FROM notifications WHERE user_id = $1 AND type = $2`, u, NotifTypePathReminder).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}
	if title != "Day 1 is here whenever you're ready: remind-list" || body != "- a" {
		t.Fatalf("title %q body %q", title, body)
	}
	run("2026-03-10T08:30:00Z")
	if count() != 1 {
		t.Fatalf("same-day repeat duplicated: %d", count())
	}

	if run("2026-03-12T08:05:00Z") != 0 || count() != 1 {
		t.Fatal("reminded after the pause outlasted pathReminderPauseDays")
	}

	for _, tag := range tags {
		if _, err := pool.Exec(ctx, `INSERT INTO user_problem_progress (user_id, topic_tag, status) VALUES ($1, $2, 'done')`, u, tag); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO path_item_acks (user_id, path_id, topic_tag) VALUES ($1, $2, $3)`, u, p.ID, tag); err != nil {
			t.Fatal(err)
		}
	}
	if run("2026-03-11T08:05:00Z") != 0 || count() != 1 {
		t.Fatal("reminded although the whole path is done")
	}
}
