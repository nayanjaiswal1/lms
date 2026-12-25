package weeklyrecap

import (
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/habit"
)

var friday = time.Date(2026, 10, 9, 15, 0, 0, 0, time.UTC)

func TestCurrentStreak(t *testing.T) {
	daily := habit.Habit{Cadence: habit.CadenceDaily, TargetCount: 1}
	weekdays := habit.Habit{Cadence: habit.CadenceWeekly, TargetCount: 1, Weekdays: []int32{1, 3, 5}}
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

func TestWeekStart(t *testing.T) {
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
}

func TestPeriodWindow(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	week, err := weekPeriod("2026-W41")
	if err != nil {
		t.Fatal(err)
	}
	feb, err := monthPeriod("2026-02")
	if err != nil || feb.prev != "2026-01" || feb.next != "2026-03" {
		t.Fatalf("february: %+v, %v", feb, err)
	}
	march, err := monthPeriod("2026-03")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		p               period
		now, to, prevTo time.Time
		running         bool
	}{
		{"running week stops at now and compares the same span", week, friday, friday, friday.AddDate(0, 0, -7), true},
		{"past week spans 7 days", week, friday.AddDate(0, 0, 14), day(10, 12), day(10, 5), false},
		{"past month compares whole months of different length", feb, day(6, 1), day(3, 1), day(2, 1), false},
		{"running month compares the same span", march, day(3, 11), day(3, 11), day(2, 11), true},
		{"a longer running month never counts its own days twice", march, day(3, 31), day(3, 31), day(3, 1), true},
	} {
		if to, prevTo, running := tc.p.window(tc.now); !to.Equal(tc.to) || !prevTo.Equal(tc.prevTo) || running != tc.running {
			t.Errorf("%s: got %v %v %v", tc.name, to, prevTo, running)
		}
	}
	for _, bad := range []string{"", "2026-00", "2026-13", "2026-W41", "2026-1"} {
		if _, err := monthPeriod(bad); err == nil {
			t.Errorf("monthPeriod(%q) must fail", bad)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	var b strings.Builder
	err := WriteCSV(&b, "2026-10", []Stat{{Label: "Quizzes taken", Count: 4, Previous: 1}}, []HabitStreak{{Name: "a, \"b\"", Streak: 3, Cadence: habit.CadenceDaily}})
	want := "Period,Measure,Value,Unit,Period before\n2026-10,Quizzes taken,4,times,1\n2026-10,\"Habit streak: a, \"\"b\"\"\",3,days,\n"
	if err != nil || b.String() != want {
		t.Fatalf("got %q, %v", b.String(), err)
	}
}
