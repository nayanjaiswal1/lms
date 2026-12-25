package weeklyrecap

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/nayanjaiswal1/kit/httputil"
)

type period struct {
	key, prev, next string
	start, end      time.Time
	prevStart       time.Time
}

func weekPeriod(key string) (period, error) {
	start, err := WeekStart(key)
	if err != nil {
		return period{}, err
	}
	end, prev := start.Add(weekDuration), start.Add(-weekDuration)
	return period{key: key, prev: WeekKey(prev), next: WeekKey(end), start: start, end: end, prevStart: prev}, nil
}

func monthPeriod(key string) (period, error) {
	start, err := time.Parse(monthLayout, key)
	if err != nil {
		return period{}, fmt.Errorf("weeklyrecap: invalid month %q", key)
	}
	end, prev := start.AddDate(0, 1, 0), start.AddDate(0, -1, 0)
	return period{key: key, prev: prev.Format(monthLayout), next: end.Format(monthLayout), start: start, end: end, prevStart: prev}, nil
}

func (p period) window(now time.Time) (to, prevTo time.Time, running bool) {
	if !now.Before(p.end) {
		return p.end, p.start, false
	}
	prevTo = p.prevStart.Add(now.Sub(p.start))
	if prevTo.After(p.start) {
		prevTo = p.start
	}
	return now, prevTo, true
}

type MonthRecap struct {
	Month     string        `json:"month"`
	PrevMonth string        `json:"prev_month"`
	NextMonth string        `json:"next_month"`
	Start     time.Time     `json:"start"`
	End       time.Time     `json:"end"`
	Stats     []Stat        `json:"stats"`
	Streaks   []HabitStreak `json:"streaks"`
}

func WriteCSV(w io.Writer, key string, stats []Stat, streaks []HabitStreak) error {
	rows := [][]string{{"Period", "Measure", "Value", "Unit", "Period before"}}
	for _, s := range stats {
		rows = append(rows, []string{key, s.Label, strconv.Itoa(s.Count), "times", strconv.Itoa(s.Previous)})
	}
	for _, s := range streaks {
		rows = append(rows, []string{key, httputil.CSVCell("Habit streak: " + s.Name), strconv.Itoa(s.Streak), cadenceUnit[s.Cadence] + "s", ""})
	}
	if err := csv.NewWriter(w).WriteAll(rows); err != nil {
		return fmt.Errorf("weeklyrecap: csv: %w", err)
	}
	return nil
}
