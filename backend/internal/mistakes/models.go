package mistakes

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrNotFound = errors.New("mistakes: not found")

const MaxCategoryLen = 60

var SuggestedCategories = []string{
	"tense", "article", "preposition", "subject_verb_agreement", "spelling",
	"sentence_fragment", "run_on", "vocabulary", "punctuation", "other",
}

func NormalizeCategory(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > MaxCategoryLen {
		return "", fmt.Errorf("mistakes: category must be 1 to %d characters", MaxCategoryLen)
	}
	return s, nil
}

const (
	StatusNew       = "new"
	StatusRecurring = "recurring"
	StatusImproving = "improving"
	StatusResolved  = "resolved"
)

type Entry struct {
	ID             string     `json:"id"`
	UserID         string     `json:"-"`
	Category       string     `json:"category"`
	SubTopic       string     `json:"sub_topic"`
	OriginalText   string     `json:"original_text"`
	CorrectedText  string     `json:"corrected_text"`
	ContextTag     *string    `json:"context_tag,omitempty"`
	SourceModuleID *string    `json:"source_module_id,omitempty"`
	PathID         *string    `json:"path_id,omitempty"`
	TopicTag       *string    `json:"topic_tag,omitempty"`
	Subject        *string    `json:"subject,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	Status         string     `json:"status"`
}

type LogRequest struct {
	Category       string  `json:"category"`
	SubTopic       string  `json:"sub_topic"`
	OriginalText   string  `json:"original_text"`
	CorrectedText  string  `json:"corrected_text"`
	ContextTag     *string `json:"context_tag,omitempty"`
	SourceModuleID *string `json:"source_module_id,omitempty"`

	PathID  *string `json:"path_id,omitempty"`
	Subject *string `json:"subject,omitempty"`

	TopicTag *string `json:"topic_tag,omitempty"`

	ErrType string `json:"err_type,omitempty"`
}

type ListFilter struct {
	Category   *string
	ContextTag *string
	PathID     *string
	TopicTag   *string
	Subject    *string
	From       *time.Time
	To         *time.Time

	PointRef *int

	Limit  int
	Offset int
}

const DefaultListLimit = 200
const MaxListLimit = 500

type CategorySummary struct {
	Category        string    `json:"category"`
	Total           int       `json:"total"`
	FirstOccurredAt time.Time `json:"first_occurred_at"`
	LastOccurredAt  time.Time `json:"last_occurred_at"`

	Trend string `json:"trend"`
}

const (
	TrendWorsening = "worsening"
	TrendStable    = "stable"
	TrendImproving = "improving"
)
