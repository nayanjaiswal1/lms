package revisionplan

import (
	"errors"
	"time"
)

const (
	StatusGenerating = "generating"
	StatusReady      = "ready"
	StatusFailed     = "failed"
)

var ErrNotFound = errors.New("revisionplan: not found")

type RevisionPlan struct {
	ID              string     `json:"id"`
	UserID          string     `json:"-"`
	CourseID        string     `json:"course_id"`
	OrgID           string     `json:"-"`
	Status          string     `json:"status"`
	GenerationError *string    `json:"generation_error,omitempty"`
	GeneratedAt     *time.Time `json:"generated_at"`
	Topics          []Topic    `json:"topics,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Topic struct {
	ID             string  `json:"id"`
	ModuleID       *string `json:"module_id,omitempty"`
	Title          string  `json:"title"`
	Reason         string  `json:"reason"`
	Recommendation string  `json:"recommendation"`
	Priority       int     `json:"priority"`
	Position       int     `json:"position"`
}

type CourseSignals struct {
	CourseTitle string
	Modules     []ModuleSignal
}

type ModuleSignal struct {
	ModuleID             string
	Title                string
	SectionTitle         string
	Reflection           string
	QuestionsTotal       int
	QuestionsEverCorrect int
	WrongAttempts        int
}
