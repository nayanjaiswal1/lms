package digest

import "time"

func DueCadences(anchorDate, today time.Time) []Cadence {
	if anchorDate.IsZero() {
		return nil
	}
	days := daysBetween(anchorDate, today)
	if days <= 0 {
		return nil
	}
	var out []Cadence
	if days%3 == 0 {
		out = append(out, CadenceD3)
	}
	if days%7 == 0 {
		out = append(out, CadenceWeekly)
	}
	if days%30 == 0 {
		out = append(out, CadenceMonthly)
	}
	return out
}

func daysBetween(from, to time.Time) int {
	from = from.Truncate(24 * time.Hour)
	to = to.Truncate(24 * time.Hour)
	return int(to.Sub(from).Hours() / 24)
}

func MergeCadences(hasActivityToday bool, due []Cadence) []Cadence {
	var out []Cadence
	if hasActivityToday {
		out = append(out, CadenceDaily)
	}
	out = append(out, due...)
	return out
}

func ShouldSend(cadences []Cadence) bool {
	return len(cadences) > 0
}

func LocalMidnight(t time.Time, loc *time.Location) time.Time {
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, loc)
}

func WindowFor(cadences []Cadence, now time.Time, loc *time.Location) (start, end time.Time) {
	maxDays := 1
	for _, c := range cadences {
		if d := c.PeriodDays(); d > maxDays {
			maxDays = d
		}
	}
	return LocalMidnight(now, loc).AddDate(0, 0, -(maxDays - 1)), now
}
