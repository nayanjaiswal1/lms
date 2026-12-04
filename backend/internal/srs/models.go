package srs

import "time"

type Card struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	QuestionID     *string    `json:"question_id,omitempty"`
	AnnotationID   *string    `json:"annotation_id,omitempty"`
	Front          string     `json:"front"`
	Back           string     `json:"back"`
	SourceType     string     `json:"source_type"`
	IntervalDays   int        `json:"interval_days"`
	Repetitions    int        `json:"repetitions"`
	EaseFactor     float64    `json:"ease_factor"`
	DueDate        string     `json:"due_date"`
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`

	Lapses int `json:"lapses"`
}

type ReviewRequest struct {
	CardID  string `json:"card_id"`
	Quality int    `json:"quality"`
	Attempt
}

const (
	ModeFlashcard = "flashcard"
	ModeMCQ       = "mcq"
	ModeFreeText  = "free_text"
)

type Attempt struct {
	Mode   string `json:"mode,omitempty"`
	Answer string `json:"answer,omitempty"`
}

func (a Attempt) Normalized() (Attempt, bool) {
	switch a.Mode {
	case "":
		a.Mode = ModeFlashcard
	case ModeFlashcard, ModeMCQ, ModeFreeText:
	default:
		return a, false
	}
	return a, true
}

type ReviewResult struct {
	NextDue      string  `json:"next_due"`
	IntervalDays int     `json:"interval_days"`
	EaseFactor   float64 `json:"ease_factor"`
}

type DueCardsResponse struct {
	Cards []Card `json:"cards"`
	Total int    `json:"total"`
}

type CreateCardRequest struct {
	QuestionID   *string `json:"question_id,omitempty"`
	AnnotationID *string `json:"annotation_id,omitempty"`
	Front        string  `json:"front"`
	Back         string  `json:"back"`
	SourceType   string  `json:"source_type"`
}
