package paths

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

// Move on logs moved_on and keeps the open item visible as carried over; syncing twice adds no second row; a
// restart while paused logs restarted.
func TestPathPauseLog(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "pause-log")
	p := newList(t, ctx, repo, u, "pause-list")
	for i, off := range []int{0, 1} {
		off := off
		if _, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: string(rune('a' + i)), DayOffset: &off}); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now().UTC().AddDate(0, 0, -3).Format(time.DateOnly)
	if err := repo.SetStartedOn(ctx, u, p.ID, start); err != nil {
		t.Fatal(err)
	}
	logged := func(how string) (n int) {
		_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM path_pauses WHERE user_id = $1 AND path_id = $2 AND how = $3`, u, p.ID, how).Scan(&n)
		return n
	}

	if _, err := repo.AdvancePath(ctx, "", u, "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Fatal("advance on an untracked path succeeded")
	}
	plan, err := repo.AdvancePath(ctx, "", u, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if logged(pauseMovedOn) != 1 || len(plan.CarriedOver) != 1 || plan.Day != 2 {
		t.Fatalf("moved_on rows %d, carried %d, day %d", logged(pauseMovedOn), len(plan.CarriedOver), plan.Day)
	}
	if _, err := repo.AdvancePath(ctx, "", u, p.ID); !errors.Is(err, ErrNotPaused) {
		t.Fatalf("second advance on a fresh day: %v", err)
	}

	// Moving on starts day 2 today, so it is not paused yet and restarting logs nothing. Re-dating the start
	// back pauses day 1 again (a different wait than the one moved on from); restarting from there logs it, then a repeat sync adds nothing.
	if err := repo.SetStartedOn(ctx, u, p.ID, time.Now().UTC().AddDate(0, 0, -4).Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	if logged(pauseRestarted) != 0 {
		t.Fatalf("restart of an unpaused path logged %d rows", logged(pauseRestarted))
	}
	if err := repo.SetStartedOn(ctx, u, p.ID, time.Now().UTC().AddDate(0, 0, -2).Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	if logged(pauseRestarted) != 1 {
		t.Fatalf("restarted rows %d, want 1", logged(pauseRestarted))
	}
	for range 2 {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := syncDayTx(ctx, tx, u, []string{p.ID}); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var total int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM path_pauses WHERE user_id = $1 AND path_id = $2`, u, p.ID).Scan(&total)
	if total != 2 {
		t.Fatalf("pause rows after repeat sync = %d, want 2", total)
	}
}

// A problem solved elsewhere (no sheet confirmed it) is not done on the sheet for the day plan until it is
// confirmed there.
func TestDayPlanNeedsConfirmation(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	ctx := context.Background()
	u := seedRoadmapUser(t, ctx, repo, "day-confirm")
	p := newList(t, ctx, repo, u, "day-confirm-list")
	off := 0
	it, err := repo.AddItem(ctx, p.ID, "", AddItemRequest{Title: "a", DayOffset: &off})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetStartedOn(ctx, u, p.ID, time.Now().UTC().Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	done := func() bool {
		plans, err := TodayAndOverdue(ctx, pool, "", u, time.Now())
		if err != nil || len(plans) != 1 || len(plans[0].Today) != 1 {
			t.Fatalf("plans = %+v, %v", plans, err)
		}
		return plans[0].Today[0].Done
	}

	status := "done"
	if _, err := repo.UpsertProgress(ctx, u, it.TopicTag, status, "", nil); err != nil {
		t.Fatal(err)
	}
	if done() {
		t.Fatal("a problem solved elsewhere counted as done before it was confirmed on the sheet")
	}
	if _, err := repo.UpsertProgress(ctx, u, it.TopicTag, status, p.ID, nil); err != nil {
		t.Fatal(err)
	}
	if !done() {
		t.Fatal("confirmed problem is not done on the sheet")
	}
}
