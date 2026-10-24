package sheets

import (
	"fmt"
	"time"
)

const (
	// MaxRevisionSteps caps how many revisions one schedule can hold.
	MaxRevisionSteps = 10
	// MaxRevisionIntervalDays caps a single step.
	MaxRevisionIntervalDays = 365
)

// DefaultRevisionIntervals is the schedule of a user who never customised a
// sheet: revise 1, 3, 5 and 7 days after the previous milestone.
func DefaultRevisionIntervals() []int { return []int{1, 3, 5, 7} }

// ValidateIntervals checks a user-chosen schedule: 1..MaxRevisionSteps steps,
// each 1..MaxRevisionIntervalDays days.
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

// NextDue is when the next revision is due: anchor (the solve date, or the date
// of the latest revision) plus the length of the step after the reviewsDone
// revisions already made. nil once every step is done.
func NextDue(anchor time.Time, intervals []int, reviewsDone int) *time.Time {
	if reviewsDone < 0 || reviewsDone >= len(intervals) {
		return nil
	}
	due := anchor.AddDate(0, 0, intervals[reviewsDone])
	return &due
}

// dayOf is the calendar day (UTC) of t, for comparing revision dates without
// the time of day getting in the way.
func dayOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// withinDays reports whether at falls on or after lower's day and on or before
// upper's day; a nil lower means no lower bound.
func withinDays(at time.Time, lower *time.Time, upper time.Time) bool {
	if lower != nil && dayOf(at).Before(dayOf(*lower)) {
		return false
	}
	return !dayOf(at).After(dayOf(upper))
}
