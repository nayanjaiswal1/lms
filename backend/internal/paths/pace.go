package paths

import (
	"errors"
	"math"
	"time"
)

const (
	BehindThresholdPct = 15.0

	DefaultItemMinutes = 60

	MinWeeklyMinutes = 120

	MinTimeframeWeeks = 1
	MaxTimeframeWeeks = 104

	hoursPerWeek = 24 * 7
)

var (
	ErrNotBehind = errors.New("paths: path is on schedule")
	ErrNotActive = errors.New("paths: path not active")

	ErrNotPaused = errors.New("paths: path is not paused")
)

type Pace struct {
	ExpectedPct    float64
	ProgressPct    float64
	IsBehind       bool
	IsAhead        bool
	WeeksRemaining int
}

func elapsedWeeks(start, now time.Time) float64 {
	return math.Max(0, now.Sub(start).Hours()/hoursPerWeek)
}

func ComputePace(total, done, timeframeWeeks int, start, now time.Time) Pace {
	if total <= 0 || timeframeWeeks <= 0 {
		return Pace{}
	}
	elapsed := elapsedWeeks(start, now)
	p := Pace{
		ExpectedPct:    math.Min(100, elapsed/float64(timeframeWeeks)*100),
		ProgressPct:    float64(done) / float64(total) * 100,
		WeeksRemaining: max(0, int(math.Ceil(float64(timeframeWeeks)-elapsed))),
	}
	p.IsBehind = done < total && p.ExpectedPct-p.ProgressPct > BehindThresholdPct
	p.IsAhead = done > 0 && done < total && p.ProgressPct-p.ExpectedPct > BehindThresholdPct && elapsed >= 1
	return p
}

func (s *Path) applyPace(now time.Time) {
	if !s.Generated() || s.Status != StatusActive || s.TimeframeWeeks == nil {
		return
	}
	start := s.CreatedAt
	if s.GeneratedAt != nil {
		start = *s.GeneratedAt
	}
	p := ComputePace(s.ItemCount, s.SolvedCount, *s.TimeframeWeeks, start, now)
	s.ExpectedPct, s.ProgressPct, s.IsBehind, s.IsAhead, s.WeeksRemaining = p.ExpectedPct, p.ProgressPct, p.IsBehind, p.IsAhead, p.WeeksRemaining
}

func ReplanWeeks(elapsed float64, completedMinutes, remainingMinutes int) (total, remaining int) {
	elapsedCeil := max(MinTimeframeWeeks, int(math.Ceil(elapsed)))
	pace := math.Max(MinWeeklyMinutes, float64(completedMinutes)/math.Max(elapsed, 1))
	remaining = int(math.Ceil(float64(remainingMinutes) / pace))
	total = min(MaxTimeframeWeeks, max(MinTimeframeWeeks, elapsedCeil+remaining))
	return total, max(0, total-elapsedCeil)
}

func distributeWeeks(weeks int, remainingMinutes []int) []*int {
	sum := 0
	for _, m := range remainingMinutes {
		sum += m
	}
	out := make([]*int, len(remainingMinutes))
	for i, m := range remainingMinutes {
		if m <= 0 || sum == 0 {
			continue
		}
		w := max(1, int(math.Round(float64(weeks)*float64(m)/float64(sum))))
		out[i] = &w
	}
	return out
}
