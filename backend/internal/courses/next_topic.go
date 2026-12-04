package courses

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	NextReasonContinue = "continue"
	NextReasonStart    = "start"
	NextReasonInterest = "interest"
	NextReasonLevel    = "level"
)

const maxNextTopicSkip = 50

var difficultyRank = map[string]int{DifficultyBeginner: 0, DifficultyIntermediate: 1, DifficultyAdvanced: 2}

func lastTouched(e Enrollment) time.Time {
	if e.Progress.LastActivityAt != nil {
		return *e.Progress.LastActivityAt
	}
	return e.EnrolledAt
}

func started(e Enrollment) bool {
	return e.Progress.LastActivityAt != nil || e.Progress.Pct > 0
}

func pickContinue(enrollments []Enrollment, skip map[string]bool) (Enrollment, bool) {
	return pickEnrolled(enrollments, skip, true)
}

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

func (s *Service) GetNextTopic(ctx context.Context, orgID, userID string, skipCourseIDs []string) (NextTopic, error) {
	active, err := s.repo.AllMyEnrollments(ctx, userID, orgID, false)
	if err != nil {
		return NextTopic{}, fmt.Errorf("courses.GetNextTopic: %w", err)
	}
	archived, err := s.repo.AllMyEnrollments(ctx, userID, orgID, true)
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
