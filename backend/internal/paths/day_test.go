package paths

import (
	"testing"
	"time"
)

func TestAdvance(t *testing.T) {
	d := func(s string) time.Time {
		v, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ptr := func(s string) *time.Time { v := d(s); return &v }
	open := dayStat{Open: 1}

	cases := []struct {
		name        string
		cur         int
		since       string
		today       string
		days        dayStats
		wantCur     int
		wantSince   string
		wantPauses  int
		wantPaused  bool
		wantFinish  bool
		wantPauseOn int
	}{
		{name: "on schedule", since: "2026-03-01", today: "2026-03-01",
			days: dayStats{Last: 1, By: map[int]dayStat{0: open}}, wantSince: "2026-03-01"},
		{name: "partial day pauses", since: "2026-03-01", today: "2026-03-03",
			days: dayStats{Last: 1, By: map[int]dayStat{0: open}}, wantSince: "2026-03-01", wantPaused: true},
		{name: "5-day absence then finishing the day", since: "2026-03-01", today: "2026-03-06",
			days:    dayStats{Last: 1, By: map[int]dayStat{0: {LastDone: ptr("2026-03-06")}}},
			wantCur: 0, wantSince: "2026-03-01", wantPauses: 1, wantPauseOn: 5},
		{name: "next day starts the day after finishing", cur: 0, since: "2026-03-01", today: "2026-03-07",
			days:    dayStats{Last: 1, By: map[int]dayStat{0: {LastDone: ptr("2026-03-06")}, 1: open}},
			wantCur: 1, wantSince: "2026-03-07", wantPauses: 1, wantPauseOn: 5},
		{name: "rest day passes", since: "2026-03-01", today: "2026-03-03",
			days:    dayStats{Last: 2, By: map[int]dayStat{0: {LastDone: ptr("2026-03-01")}, 2: open}},
			wantCur: 2, wantSince: "2026-03-03"},
		{name: "last day passed is finished", since: "2026-03-01", today: "2026-03-02",
			days:    dayStats{Last: 0, By: map[int]dayStat{0: {LastDone: ptr("2026-03-01")}}},
			wantCur: 1, wantSince: "2026-03-02", wantFinish: true},
		{name: "start in the future", since: "2026-03-10", today: "2026-03-01",
			days: dayStats{Last: 1, By: map[int]dayStat{0: open}}, wantSince: "2026-03-10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tp := trackedPath{StartedOn: d(c.since), Since: d(c.since), Cur: c.cur}
			s := stateOf(tp, d(c.today), c.days)
			if s.Cur != c.wantCur || s.Since.Format(time.DateOnly) != c.wantSince {
				t.Fatalf("cursor = %d since %s, want %d since %s", s.Cur, s.Since.Format(time.DateOnly), c.wantCur, c.wantSince)
			}
			if s.Paused != c.wantPaused || s.Finished != c.wantFinish || len(s.Pauses) != c.wantPauses {
				t.Fatalf("paused=%v finished=%v pauses=%d, want %v %v %d", s.Paused, s.Finished, len(s.Pauses), c.wantPaused, c.wantFinish, c.wantPauses)
			}
			if c.wantPauses == 1 {
				if got := int(s.Pauses[0].ResumedOn.Sub(s.Pauses[0].PausedOn).Hours() / 24); got != c.wantPauseOn {
					t.Fatalf("pause lasted %d days, want %d", got, c.wantPauseOn)
				}
			}
		})
	}
}

func TestDaysBehindStopsWhilePaused(t *testing.T) {
	start := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	days := dayStats{Last: 5, By: map[int]dayStat{0: {Open: 2}, 1: {Open: 1}}}
	tracked := trackedPath{StartedOn: start, Since: start, Cur: 0}

	for _, today := range []time.Time{start.AddDate(0, 0, 3), start.AddDate(0, 0, 33)} {
		s := stateOf(tracked, today, days)
		if !s.Paused || s.DaysBehind != 0 {
			t.Fatalf("on %s: paused=%v days_behind=%d, want paused with 0 behind", today.Format(time.DateOnly), s.Paused, s.DaysBehind)
		}
	}
}
