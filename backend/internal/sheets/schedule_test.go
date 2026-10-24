package sheets

import (
	"testing"
	"time"
)

func TestValidateIntervals(t *testing.T) {
	long := make([]int, MaxRevisionSteps+1)
	for i := range long {
		long[i] = 1
	}
	for _, tc := range []struct {
		name string
		in   []int
		ok   bool
	}{
		{"default", DefaultRevisionIntervals(), true},
		{"single step", []int{30}, true},
		{"max steps", long[:MaxRevisionSteps], true},
		{"upper bound", []int{MaxRevisionIntervalDays}, true},
		{"empty", nil, false},
		{"too many steps", long, false},
		{"zero days", []int{1, 0}, false},
		{"negative", []int{-3}, false},
		{"over a year", []int{MaxRevisionIntervalDays + 1}, false},
	} {
		if err := ValidateIntervals(tc.in); (err == nil) != tc.ok {
			t.Errorf("%s: ValidateIntervals(%v) = %v, want ok=%v", tc.name, tc.in, err, tc.ok)
		}
	}
}

func TestNextDue(t *testing.T) {
	anchor := time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC)
	steps := []int{1, 3, 5, 7}
	for done, wantDays := range steps {
		got := NextDue(anchor, steps, done)
		if got == nil || !got.Equal(anchor.AddDate(0, 0, wantDays)) {
			t.Errorf("after %d revisions: got %v, want anchor+%dd", done, got, wantDays)
		}
	}
	if got := NextDue(anchor, steps, len(steps)); got != nil {
		t.Errorf("schedule complete: got %v, want nil", got)
	}
	if got := NextDue(anchor, steps, -1); got != nil {
		t.Errorf("negative count: got %v, want nil", got)
	}
	// a month boundary is crossed by calendar days, not by 24h blocks
	if got := NextDue(anchor, []int{3}, 0); got.Month() != time.April || got.Day() != 2 {
		t.Errorf("month rollover: got %v", got)
	}
}

func TestWithinDays(t *testing.T) {
	lower := time.Date(2026, 3, 10, 18, 0, 0, 0, time.UTC)
	upper := time.Date(2026, 3, 20, 8, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		at    time.Time
		lower *time.Time
		ok    bool
	}{
		{"same day as lower, earlier hour", time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), &lower, true},
		{"day before lower", time.Date(2026, 3, 9, 23, 0, 0, 0, time.UTC), &lower, false},
		{"between", time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC), &lower, true},
		{"same day as upper, later hour", time.Date(2026, 3, 20, 23, 0, 0, 0, time.UTC), &lower, true},
		{"day after upper", time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC), &lower, false},
		{"no lower bound", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), nil, true},
	} {
		if got := withinDays(tc.at, tc.lower, upper); got != tc.ok {
			t.Errorf("%s: withinDays = %v, want %v", tc.name, got, tc.ok)
		}
	}
}
