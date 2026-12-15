package activity

import "time"

const (
	KindModuleCompleted = "module_completed"
	KindCourseCompleted = "course_completed"
	KindQuizAttempt     = "quiz_attempt"
	KindReflection      = "reflection"
	KindPathSolved      = "path_problem_solved"
	KindLabCompleted    = "lab_completed"
	KindCardReviewed    = "card_reviewed"

	repeatWindow = "30 minutes"
)

type Entry struct {
	Key        string    `json:"key"`
	Kind       string    `json:"kind"`
	OccurredAt time.Time `json:"occurred_at"`
	Day        string    `json:"day"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary,omitempty"`
	RefID      string    `json:"ref_id,omitempty"`
	RefType    string    `json:"ref_type,omitempty"`
	RefSlug    string    `json:"ref_slug,omitempty"`
	Count      int       `json:"count,omitempty"`
}

type Page struct {
	Entries    []Entry `json:"entries"`
	NextCursor string  `json:"next_cursor,omitempty"`
}
