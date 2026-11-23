// Package mistakes implements the Mistake & Progress Ledger: a first-class,
// timestamped event log for student mistakes (tense, articles, spelling,
// etc.), separate from course modules (static content) and from
// courses.LessonReflection (free-text understanding notes). Trend,
// recurrence, and per-category counts are derived at read time from this one
// table — a single learner's ledger is a few hundred to a few thousand rows,
// not an analytics-at-scale dataset, so a materialized snapshot would cost
// more in staleness than it saves in query time. Spaced revision reuses
// internal/srs's existing SM-2 engine (source_type="mistake") rather than a
// second scheduler.
package mistakes

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrNotFound = errors.New("mistakes: not found")

// MaxCategoryLen bounds a free-text mistake category (the learner's own
// subject decides the vocabulary: "tense", "off-by-one", "sandhi", ...).
const MaxCategoryLen = 60

// SuggestedCategories are the English-practice seed values offered as
// defaults; they are suggestions only, any trimmed 1..MaxCategoryLen text is
// accepted.
var SuggestedCategories = []string{
	"tense", "article", "preposition", "subject_verb_agreement", "spelling",
	"sentence_fragment", "run_on", "vocabulary", "punctuation", "other",
}

// NormalizeCategory trims s and checks its length (in runes), so a bad value
// surfaces as a clean 422/tool-error before any DB call.
func NormalizeCategory(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > MaxCategoryLen {
		return "", fmt.Errorf("mistakes: category must be 1 to %d characters", MaxCategoryLen)
	}
	return s, nil
}

// Status is derived at read time, never stored (see Repo.List): "new" is the
// first-ever row for a (category, sub_topic) pair, "recurring"/"improving"
// compare the gap before the latest occurrence against the gap before that,
// and "resolved" means the mistake's SRS card is mastered (interval >=
// MasteredIntervalDays); Entry.ResolvedAt is that card's last review.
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

// LogRequest is the input for logging a new mistake.
type LogRequest struct {
	Category       string  `json:"category"`
	SubTopic       string  `json:"sub_topic"`
	OriginalText   string  `json:"original_text"`
	CorrectedText  string  `json:"corrected_text"`
	ContextTag     *string `json:"context_tag,omitempty"`
	SourceModuleID *string `json:"source_module_id,omitempty"`
	// PathID and Subject optionally scope the mistake to one path / free-text subject.
	PathID  *string `json:"path_id,omitempty"`
	Subject *string `json:"subject,omitempty"`
	// TopicTag links the mistake to a path item (problem/lesson) by its topic_tag.
	TopicTag *string `json:"topic_tag,omitempty"`
	// ErrType optionally classifies the miss for the knowledge ledger (knowledge.Err*).
	ErrType string `json:"err_type,omitempty"`
}

// ListFilter narrows GET /api/mistakes / get_mistake_history.
type ListFilter struct {
	Category   *string
	ContextTag *string
	PathID     *string
	TopicTag   *string
	Subject    *string
	From       *time.Time
	To         *time.Time
	// PointRef narrows to the mistakes behind one knowledge point (user_concept_state.ref).
	PointRef *int
	// Limit caps the returned rows; zero means DefaultListLimit.
	Limit int
}

// DefaultListLimit and MaxListLimit bound Repo.List — a years-old account
// can accumulate thousands of mistake entries, and this has no page UI, just
// a most-recent-first feed, so a fixed cap (not offset pagination) is enough.
const DefaultListLimit = 200
const MaxListLimit = 500

// CategorySummary is one row of the per-category dashboard/chart data.
type CategorySummary struct {
	Category        string    `json:"category"`
	Total           int       `json:"total"`
	FirstOccurredAt time.Time `json:"first_occurred_at"`
	LastOccurredAt  time.Time `json:"last_occurred_at"`
	// Trend compares occurrence counts in the last 7 days against the 7 days
	// before that — "worsening", "stable", or "improving".
	Trend string `json:"trend"`
}

const (
	TrendWorsening = "worsening"
	TrendStable    = "stable"
	TrendImproving = "improving"
)
