package weeklyrecap

import (
	"fmt"
	"time"
)

const (
	weekDuration = 7 * 24 * time.Hour
	// isoWeekAnchorDay is January 4th, always inside ISO week 1.
	isoWeekAnchorDay = 4
)

// WeekKey is the ISO "year-week" key ("2026-W41") the recap page, email link
// and job idempotency keys share.
func WeekKey(t time.Time) string {
	y, w := t.UTC().ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

// WeekStart parses a WeekKey into the Monday 00:00 UTC that opens the week.
// It rejects keys that are not a real ISO week (e.g. "2026-W54").
func WeekStart(key string) (time.Time, error) {
	var y, w int
	if n, err := fmt.Sscanf(key, "%d-W%d", &y, &w); err != nil || n != 2 {
		return time.Time{}, fmt.Errorf("weeklyrecap: invalid week %q", key)
	}
	anchor := time.Date(y, time.January, isoWeekAnchorDay, 0, 0, 0, 0, time.UTC)
	monday := anchor.AddDate(0, 0, -((int(anchor.Weekday())+6)%7)+(w-1)*7)
	if WeekKey(monday) != fmt.Sprintf("%d-W%02d", y, w) {
		return time.Time{}, fmt.Errorf("weeklyrecap: invalid week %q", key)
	}
	return monday, nil
}

// Window returns the half-open [from, to) span a week's activity is counted
// over, and the start of the same-length span before it (used for the
// change-vs-last-week figures). The running week is cut at now.
func Window(start, now time.Time) (from, to, prevFrom time.Time) {
	to = start.Add(weekDuration)
	if now.Before(to) {
		to = now
	}
	return start, to, start.Add(-weekDuration)
}
