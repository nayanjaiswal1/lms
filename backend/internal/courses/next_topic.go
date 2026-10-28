package courses

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Why a NextTopic was picked.
const (
	NextReasonContinue = "continue" // an enrolled course the student has started but not finished
	NextReasonStart    = "start"    // an enrolled course the student has not opened yet
	NextReasonInterest = "interest" // a new course tagged with a stated topic interest
	NextReasonLevel    = "level"    // a new course at the student's next difficulty step
)

// maxNextTopicSkip caps the "already shown" ids a caller may pass.
const maxNextTopicSkip = 50

var difficultyRank = map[string]int{DifficultyBeginner: 0, DifficultyIntermediate: 1, DifficultyAdvanced: 2}

// lastTouched is when the student last worked on an enrollment.
func lastTouched(e Enrollment) time.Time {
	if e.Progress.LastActivityAt != nil {
		return *e.Progress.LastActivityAt
	}
	return e.EnrolledAt
}

// started reports whether the student has done anything in the course.
func started(e Enrollment) bool {
	return e.Progress.LastActivityAt != nil || e.Progress.Pct > 0
}

// pickContinue returns the started, unfinished enrolled course the student
// touched most recently, skipping ids in skip. Unpublished and archived courses
// are never suggested.
func pickContinue(enrollments []Enrollment, skip map[string]bool) (Enrollment, bool) {
	return pickEnrolled(enrollments, skip, true)
}

// pickStart returns the enrolled course the student has not opened yet,
// most recently enrolled first, under the same exclusions as pickContinue.
func pickStart(enrollments []Enrollment, skip map[string]bool) (Enrollment, bool) {
	return pickEnrolled(enrollments, skip, false)
}

func pickEnrolled(enrollments []Enrollment, skip map[string]bool, wantStarted bool) (Enrollment, bool) {
	var best Enrollment
	found := false
	for _, e := range enrollments {
		if e.ArchivedAt != nil || e.CompletedAt != nil || e.Progress.Pct >= 100 ||
			e.Course.Status != "published" || skip[e.CourseID] || started(e) != wantStarted {
			continue
		}
		if !found || lastTouched(e).After(lastTouched(best)) {
			best, found = e, true
		}
	}
	return best, found
}

// targetDifficultyRank is one step above the hardest course the student has
// completed (beginner when they have completed none), capped at advanced.
func targetDifficultyRank(enrollments []Enrollment) int {
	hardest := -1
	for _, e := range enrollments {
		if e.CompletedAt != nil {
			hardest = max(hardest, difficultyRank[e.Course.Difficulty])
		}
	}
	return min(hardest+1, difficultyRank[DifficultyAdvanced])
}

func matchesInterest(c Course, interests []string) bool {
	for _, t := range c.Tags {
		if slices.ContainsFunc(interests, func(i string) bool { return strings.EqualFold(i, t) }) {
			return true
		}
	}
	return false
}

// rankNewCourses orders candidates best-first: interest matches before the
// rest, then the smallest gap to the target difficulty, then the higher
// average rating. The sort is stable, so ties keep the caller's order.
func rankNewCourses(candidates []Course, interests []string, targetRank int) []Course {
	ranked := slices.Clone(candidates)
	gap := func(c Course) int {
		d := difficultyRank[c.Difficulty] - targetRank
		if d < 0 {
			d = -d
		}
		return d
	}
	rating := func(c Course) float64 {
		if c.AvgRating == nil {
			return 0
		}
		return *c.AvgRating
	}
	slices.SortStableFunc(ranked, func(a, b Course) int {
		if ma, mb := matchesInterest(a, interests), matchesInterest(b, interests); ma != mb {
			if ma {
				return -1
			}
			return 1
		}
		if ga, gb := gap(a), gap(b); ga != gb {
			return ga - gb
		}
		switch ra, rb := rating(a), rating(b); {
		case ra > rb:
			return -1
		case ra < rb:
			return 1
		}
		return 0
	})
	return ranked
}

// GetNextTopic suggests what the student should learn next, by rule:
//  1. the started, unfinished enrolled course they touched most recently;
//  2. otherwise an enrolled course they have not opened yet;
//  3. otherwise a course they haven't enrolled in, ranked by stated topic
//     interest, then fit to their next difficulty step, then rating.
//
// skipCourseIDs are courses already shown, so "show another" walks down the
// ranking instead of repeating. Returns ErrNotFound when nothing is left.
func (s *Service) GetNextTopic(ctx context.Context, orgID, userID string, skipCourseIDs []string) (NextTopic, error) {
	active, err := s.repo.GetMyEnrollments(ctx, userID, orgID, false)
	if err != nil {
		return NextTopic{}, fmt.Errorf("courses.GetNextTopic: %w", err)
	}
	archived, err := s.repo.GetMyEnrollments(ctx, userID, orgID, true)
	if err != nil {
		return NextTopic{}, fmt.Errorf("courses.GetNextTopic: %w", err)
	}
	skip := make(map[string]bool, len(skipCourseIDs))
	for _, id := range skipCourseIDs[:min(len(skipCourseIDs), maxNextTopicSkip)] {
		skip[id] = true
	}

	if e, ok := pickContinue(active, skip); ok {
		return NextTopic{Course: e.Course, Reason: NextReasonContinue, Progress: &e.Progress}, nil
	}

	if e, ok := pickStart(active, skip); ok {
		return NextTopic{Course: e.Course, Reason: NextReasonStart}, nil
	}

	enrolledIDs := make([]string, 0, len(active)+len(archived))
	for _, e := range slices.Concat(active, archived) {
		enrolledIDs = append(enrolledIDs, e.CourseID)
	}
	candidates, err := s.repo.ListNextTopicCandidates(ctx, orgID, enrolledIDs)
	if err != nil {
		return NextTopic{}, fmt.Errorf("courses.GetNextTopic: %w", err)
	}
	candidates = slices.DeleteFunc(candidates, func(c Course) bool { return skip[c.ID] })
	if len(candidates) == 0 {
		return NextTopic{}, ErrNotFound
	}
	interests, err := s.repo.GetTopicsInterest(ctx, userID)
	if err != nil {
		return NextTopic{}, fmt.Errorf("courses.GetNextTopic: %w", err)
	}

	top := rankNewCourses(candidates, interests, targetDifficultyRank(active))[0]
	reason := NextReasonLevel
	if matchesInterest(top, interests) {
		reason = NextReasonInterest
	}
	return NextTopic{Course: top, Reason: reason}, nil
}
