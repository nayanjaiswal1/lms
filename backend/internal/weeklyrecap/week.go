package weeklyrecap

import (
	"fmt"
	"time"
)

const (
	weekDuration = 7 * 24 * time.Hour

	isoWeekAnchorDay = 4
)

func WeekKey(t time.Time) string {
	y, w := t.UTC().ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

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

func Window(start, now time.Time) (from, to, prevFrom time.Time) {
	to = start.Add(weekDuration)
	if now.Before(to) {
		to = now
	}
	return start, to, start.Add(-weekDuration)
}
