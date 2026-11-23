// Package digest builds the nightly AI revision-digest email: one plain-text
// (optionally AI-narrated) recap per student per night, combining that
// night's learning activity, any 3-day/weekly/monthly spaced-repetition
// windows that close the same night, and any due SRS flashcards, capped at
// one email per user per calendar day (see revision_digests' UNIQUE(user_id,
// digest_date) in migration 002_revision_digest.sql). It reads from — and
// never duplicates — internal/activity (notes, reflections, mistakes,
// completions), internal/paths (spaced-repetition problem tracker), and
// internal/srs (spaced-repetition flashcards; folded in here so a student gets one nightly
// email, not two) rather than owning its own copy of that data.
package digest

import (
	"time"

	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/tasks"
)

// Cadence identifies which revision window a digest is covering. A single
// digest can carry more than one — see MergeCadences — since the 1-email/day
// cap means a night where both "daily" and "weekly" close must produce one
// merged email, never two.
type Cadence string

const (
	CadenceDaily   Cadence = "daily"
	CadenceD3      Cadence = "d3"
	CadenceWeekly  Cadence = "weekly"
	CadenceMonthly Cadence = "monthly"
)

// PeriodDays is how many days of history this cadence covers, used by
// WindowFor to size the lookback query.
func (c Cadence) PeriodDays() int {
	switch c {
	case CadenceD3:
		return 3
	case CadenceWeekly:
		return 7
	case CadenceMonthly:
		return 30
	default: // CadenceDaily and any unrecognized value
		return 1
	}
}

// AI generation status recorded on every revision_digests row — never just
// "sent" vs "not sent", since a budget cap or provider outage still sends
// the deterministic fallback content (see render.go).
const (
	AIStatusGenerated          = "generated"
	AIStatusSkippedBudget      = "skipped_budget"
	AIStatusSkippedUnavailable = "skipped_unavailable"
	AIStatusSkippedNoConsent   = "skipped_no_consent"
	AIStatusFailed             = "failed"
)

// Digest is one user's one-per-night revision digest — the in-memory shape
// that repo.InsertDigest persists as one revision_digests row.
type Digest struct {
	UserID       string
	OrgID        string
	DigestDate   string // YYYY-MM-DD, the user's local calendar date
	Cadences     []Cadence
	WindowStart  time.Time
	WindowEnd    time.Time
	AIStatus     string
	Model        string
	InputTokens  int
	OutputTokens int
	CostUSD      float64
	Subject      string
	Body         string
	// RecallCardID is the card quoted in the recall section, nil when none.
	RecallCardID *string
}

// HabitDay is one of the user's habits plus whether it has a completion
// recorded for the digest's local day.
type HabitDay struct {
	habit.Habit
	DoneToday bool
}

// Sources bundles everything gathered for one digest — the only data the AI
// prompt (PromptContext) and the deterministic fallback (Render) are allowed
// to draw from, mirroring internal/revisionplan's CourseSignals rule that
// the generator never reasons beyond what was actually gathered.
type Sources struct {
	Activity  []activity.Entry
	NextTasks []paths.PathItem
	DueCards  []srs.Card
	// DuePoints are the knowledge points due for review (same list and cap as the MCP session plan).
	DuePoints []string
	// FixedPoints are points the student got wrong and fixed in the last week.
	FixedPoints []string
	// RecallCard is the one due card quoted (Front only) in the recall
	// section; nil when nothing is due.
	RecallCard       *srs.Card
	CalendarTomorrow []calendar.Event
	TasksTomorrow    []tasks.Task
	Habits           []HabitDay
	StreakDays       int
	// PathDays is one block per followed learning path with a plan for today.
	PathDays []PathDay
	// Mistakes are the student's top recurring mistake patterns (see
	// groupMistakes); the only categories the AI may build mistake_fix on.
	Mistakes []MistakePattern
	// Loc is the user's timezone; "today" and "tomorrow" are its calendar days.
	Loc         *time.Location
	Cadences    []Cadence
	WindowStart time.Time
	WindowEnd   time.Time
}

// PathDay is one followed path's day in the digest: what was planned and done today, the student's own notes and
// today's path-linked study log, revisions due, and a preview of tomorrow (empty while the path is paused). Carried-over items stay in Plan.CarriedOver;
// nothing resets when a day is missed.
type PathDay struct {
	Plan     paths.DayPlan
	Log      string
	Due      []paths.DueRevision
	Tomorrow []paths.PlanItem
}

// MistakeExample is one logged mistake: what the student wrote and the fix.
// Corrected is prompt-only context; Render never prints it.
type MistakeExample struct {
	Original  string
	Corrected string
}

// MistakePattern is one mistake category worth a student's attention tonight.
type MistakePattern struct {
	Category   string
	CountToday int
	Count30d   int
	Trend      string           // mistakes.Trend*
	Examples   []MistakeExample // newest first, at most maxMistakeExamples
	ModuleID   *string
	// CourseSlug is the slug of ModuleID's course, for the lesson deep link.
	CourseSlug *string
	CardID     *string // the flashcard made from the newest example, if any

	entryIDs []string // annotation ids of Examples, used to attach CardID
}

// MistakeFix is the AI's suggested fix for one of Sources.Mistakes.
type MistakeFix struct {
	Category string `json:"category"`
	Pattern  string `json:"pattern"`
	Drill    string `json:"drill"`
}

// AISections is the structured reply of the AI recap call, already grounded
// against the gathered sources (see ParseAISections). The zero value means
// "no AI": Render then falls back to deterministic copy.
type AISections struct {
	Headline   string      `json:"headline"`
	Learned    []string    `json:"learned"`
	MistakeFix *MistakeFix `json:"mistake_fix"`
}
