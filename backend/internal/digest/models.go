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

type Cadence string

const (
	CadenceDaily   Cadence = "daily"
	CadenceD3      Cadence = "d3"
	CadenceWeekly  Cadence = "weekly"
	CadenceMonthly Cadence = "monthly"
)

func (c Cadence) PeriodDays() int {
	switch c {
	case CadenceD3:
		return 3
	case CadenceWeekly:
		return 7
	case CadenceMonthly:
		return 30
	default:
		return 1
	}
}

const (
	AIStatusGenerated          = "generated"
	AIStatusSkippedBudget      = "skipped_budget"
	AIStatusSkippedUnavailable = "skipped_unavailable"
	AIStatusSkippedNoConsent   = "skipped_no_consent"
	AIStatusFailed             = "failed"
)

type Digest struct {
	UserID       string
	OrgID        string
	DigestDate   string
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

	RecallCardID *string
}

type HabitDay struct {
	habit.Habit
	DoneToday bool
}

type Sources struct {
	Activity  []activity.Entry
	NextTasks []paths.PathItem
	DueCards  []srs.Card

	DuePoints []string

	FixedPoints []string

	RecallCard       *srs.Card
	CalendarTomorrow []calendar.Event
	TasksTomorrow    []tasks.Task
	Habits           []HabitDay
	StreakDays       int

	PathDays []PathDay

	Mistakes []MistakePattern

	Loc         *time.Location
	Cadences    []Cadence
	WindowStart time.Time
	WindowEnd   time.Time
}

type PathDay struct {
	Plan     paths.DayPlan
	Log      string
	Due      []paths.DueRevision
	Tomorrow []paths.PlanItem
}

type MistakeExample struct {
	Original  string
	Corrected string
}

type MistakePattern struct {
	Category   string
	CountToday int
	Count30d   int
	Trend      string
	Examples   []MistakeExample
	ModuleID   *string

	CourseSlug *string
	CardID     *string

	entryIDs []string
}

type MistakeFix struct {
	Category string `json:"category"`
	Pattern  string `json:"pattern"`
	Drill    string `json:"drill"`
}

type AISections struct {
	Headline   string      `json:"headline"`
	Learned    []string    `json:"learned"`
	MistakeFix *MistakeFix `json:"mistake_fix"`
}
