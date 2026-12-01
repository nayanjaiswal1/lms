package weeklyrecap

import (
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/habit"
)

// 2026-10-09 is a Friday.
var friday = time.Date(2026, 10, 9, 15, 0, 0, 0, time.UTC)

func TestCurrentStreak(t *testing.T) {
	daily := habit.Habit{Cadence: habit.CadenceDaily, TargetCount: 1}
	weekdays := habit.Habit{Cadence: habit.CadenceWeekly, TargetCount: 1, Weekdays: []int32{1, 3, 5}} // Mon, Wed, Fri
	weekly3 := habit.Habit{Cadence: habit.CadenceWeekly, TargetCount: 3}
	monthly := habit.Habit{Cadence: habit.CadenceMonthly, TargetCount: 1}

	cases := []struct {
		name string
		h    habit.Habit
		c    map[string]int
		want int
	}{
		{"daily run through today", daily, map[string]int{"2026-10-09": 1, "2026-10-08": 1, "2026-10-07": 1}, 3},
		{"daily today not yet done keeps the run", daily, map[string]int{"2026-10-08": 1, "2026-10-07": 1}, 2},
		{"daily gap breaks", daily, map[string]int{"2026-10-09": 1, "2026-10-07": 1}, 1},
		{"daily none", daily, map[string]int{}, 0},
		{"weekdays skip unscheduled days", weekdays, map[string]int{"2026-10-09": 1, "2026-10-07": 1, "2026-10-05": 1}, 3},
		{"weekdays missed scheduled day breaks", weekdays, map[string]int{"2026-10-09": 1, "2026-10-05": 1}, 1},
		{"weekly needs target count", weekly3, map[string]int{"2026-10-05": 3, "2026-09-28": 3, "2026-09-21": 2}, 2},
		{"weekly current week unmet keeps last week", weekly3, map[string]int{"2026-10-05": 1, "2026-09-28": 3}, 1},
		{"monthly counts any day in month", monthly, map[string]int{"2026-10-01": 1, "2026-09-01": 1, "2026-07-01": 1}, 2},
	}
	for _, tc := range cases {
		if got := CurrentStreak(tc.h, tc.c, friday); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestStreaksOmitsInactiveHabits(t *testing.T) {
	habits := []habit.Habit{
		{ID: "a", Name: "Read", Cadence: habit.CadenceDaily, TargetCount: 1},
		{ID: "b", Name: "Gym", Cadence: habit.CadenceDaily, TargetCount: 1},
	}
	comps := []habit.Completion{{HabitID: "a", PeriodStart: "2026-10-09", Count: 1}}
	got := Streaks(habits, comps, friday)
	if len(got) != 1 || got[0].Name != "Read" || got[0].Streak != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestRender(t *testing.T) {
	r := Recap{
		Stats:   stats(map[string]int{activity.KindModuleCompleted: 4, activity.KindCardReviewed: 1, "annotation:highlight": 9}, map[string]int{activity.KindModuleCompleted: 1}),
		Streaks: []HabitStreak{{Name: "Read", Streak: 1, Cadence: habit.CadenceDaily}, {Name: "Gym", Streak: 3, Cadence: habit.CadenceWeekly}},
	}
	if !r.HasContent() || !(Recap{Streaks: r.Streaks}).HasContent() || (Recap{Stats: stats(map[string]int{"annotation:highlight": 5}, nil)}).HasContent() {
		t.Fatal("activity or streaks count as content; untracked kinds do not")
	}
	body := Render(r, "https://app/learning/recap?week=2026-W41")
	for _, want := range []string{"Lessons completed: 4 (+3 vs last week)", "Flashcards reviewed: 1 (none last week)", "Read: 1 day\n", "Gym: 3 weeks", "https://app/learning/recap?week=2026-W41"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Quizzes") || strings.Contains(body, "highlight") {
		t.Errorf("zero-count and untracked kinds must be omitted:\n%s", body)
	}
}

func TestWeekStartAndWindow(t *testing.T) {
	// 2027-01-01 still belongs to ISO week 53 of 2026.
	if got := WeekKey(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)); got != "2026-W53" {
		t.Errorf("WeekKey = %s, want 2026-W53", got)
	}
	start, err := WeekStart("2026-W41")
	if err != nil || !start.Equal(time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("WeekStart(2026-W41) = %v, %v", start, err)
	}
	if got, err := WeekStart("2026-W53"); err != nil || WeekKey(got) != "2026-W53" {
		t.Errorf("2026-W53 is a real week: %v, %v", got, err)
	}
	for _, bad := range []string{"", "2026-W00", "2026-W54", "2027-W53", "nope"} {
		if _, err := WeekStart(bad); err == nil {
			t.Errorf("WeekStart(%q) must fail", bad)
		}
	}
	from, to, prev := Window(start, friday)
	if !to.Equal(friday) || !prev.Equal(start.AddDate(0, 0, -7)) || !from.Equal(start) {
		t.Errorf("running week must end at now: %v %v %v", from, to, prev)
	}
	if _, to, _ := Window(start, friday.AddDate(0, 0, 14)); !to.Equal(start.AddDate(0, 0, 7)) {
		t.Errorf("past week must span 7 days, got end %v", to)
	}
}
