package paths

import (
	"fmt"
	"time"
)

const (
	MaxRevisionSteps = 10

	MaxRevisionIntervalDays = 365
)

func DefaultRevisionIntervals() []int { return []int{1, 3, 5, 7} }

func ValidateIntervals(intervals []int) error {
	if len(intervals) == 0 || len(intervals) > MaxRevisionSteps {
		return fmt.Errorf("revision_intervals needs between 1 and %d steps", MaxRevisionSteps)
	}
	for _, d := range intervals {
		if d < 1 || d > MaxRevisionIntervalDays {
			return fmt.Errorf("each revision step must be between 1 and %d days", MaxRevisionIntervalDays)
		}
	}
	return nil
}

func NextDue(anchor time.Time, intervals []int, reviewsDone int) *time.Time {
	if reviewsDone < 0 || reviewsDone >= len(intervals) {
		return nil
	}
	due := anchor.AddDate(0, 0, intervals[reviewsDone])
	return &due
}

func dayOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func withinDays(at time.Time, lower *time.Time, upper time.Time) bool {
	if lower != nil && dayOf(at).Before(dayOf(*lower)) {
		return false
	}
	return !dayOf(at).After(dayOf(upper))
}
