package paths

import (
	"errors"
	"math"
	"time"
)

const (
	// BehindThresholdPct: a roadmap is behind when completion trails the
	// elapsed share of its timeframe by more than this many percentage points.
	BehindThresholdPct = 15.0
	// DefaultItemMinutes is used for roadmap items without estimated_minutes.
	DefaultItemMinutes = 60
	// MinWeeklyMinutes floors the observed pace so a stalled learner still
	// gets a finite plan.
	MinWeeklyMinutes = 120
	// MinTimeframeWeeks / MaxTimeframeWeeks mirror paths_timeframe_weeks_check.
	MinTimeframeWeeks = 1
	MaxTimeframeWeeks = 104

	hoursPerWeek = 24 * 7
)

var (
	ErrNotBehind = errors.New("paths: path not behind schedule")
	ErrNotActive = errors.New("paths: path not active")
	// ErrNotPaused: moving on needs a path that is waiting on a day.
	ErrNotPaused = errors.New("paths: path is not paused")
)

// Pace is the deterministic schedule status of a roadmap (no AI involved).
type Pace struct {
	ExpectedPct    float64
	ProgressPct    float64
	IsBehind       bool
	WeeksRemaining int
}

func elapsedWeeks(start, now time.Time) float64 {
	return math.Max(0, now.Sub(start).Hours()/hoursPerWeek)
}

// ComputePace compares completion with the elapsed share of the timeframe.
// A roadmap with no items, no timeframe, or every item done is never behind.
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
	return p
}

// applyPace fills the schedule fields from ItemCount / SolvedCount; only active generated paths with a timeframe get them.
func (s *Path) applyPace(now time.Time) {
	if !s.Generated() || s.Status != StatusActive || s.TimeframeWeeks == nil {
		return
	}
	start := s.CreatedAt
	if s.GeneratedAt != nil {
		start = *s.GeneratedAt
	}
	p := ComputePace(s.ItemCount, s.SolvedCount, *s.TimeframeWeeks, start, now)
	s.ExpectedPct, s.ProgressPct, s.IsBehind, s.WeeksRemaining = p.ExpectedPct, p.ProgressPct, p.IsBehind, p.WeeksRemaining
}

// ReplanWeeks returns the new total timeframe: weeks already elapsed (ceil,
// at least 1) plus the weeks the remaining minutes need at the observed pace
// (completed minutes per elapsed week, floored at MinWeeklyMinutes), clamped
// to the DB range. It also returns the weeks left from now.
func ReplanWeeks(elapsed float64, completedMinutes, remainingMinutes int) (total, remaining int) {
	elapsedCeil := max(MinTimeframeWeeks, int(math.Ceil(elapsed)))
	pace := math.Max(MinWeeklyMinutes, float64(completedMinutes)/math.Max(elapsed, 1))
	remaining = int(math.Ceil(float64(remainingMinutes) / pace))
	total = min(MaxTimeframeWeeks, max(MinTimeframeWeeks, elapsedCeil+remaining))
	return total, max(0, total-elapsedCeil)
}

// distributeWeeks splits weeks across phases proportionally to their remaining
// minutes (nil for phases with no remaining work); each open phase gets >= 1.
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
