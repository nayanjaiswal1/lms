// Package knowledge remembers what a learner knows, per key point under a
// concept, across every channel (in-app practice, MCP, revision cards).
//
// concept_attempts is the append-only ledger and the only source of truth;
// user_concept_state is a cache that Service.Recompute rebuilds by folding the
// ledger with the pure rules in this file.
package knowledge

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mindforge/backend/internal/srs"
)

// Outcome is what one ledger row records.
type Outcome string

const (
	OutcomeHit      Outcome = "hit"
	OutcomeMiss     Outcome = "miss"
	OutcomeTaught   Outcome = "taught"   // explained to the learner; never counts toward mastery
	OutcomeKnown    Outcome = "known"    // "I already know this"; re-checked after KnownRecheckDays
	OutcomeReset    Outcome = "reset"    // forget everything before this row
	OutcomeSuppress Outcome = "suppress" // "don't ask again"
)

// Status is the derived state of one point.
type Status string

const (
	StatusNew        Status = "new"
	StatusLearning   Status = "learning"
	StatusGap        Status = "gap"
	StatusStuck      Status = "stuck"
	StatusTaught     Status = "taught"
	StatusFixed      Status = "fixed"
	StatusMastered   Status = "mastered"
	StatusKnown      Status = "known"
	StatusSuppressed Status = "suppressed"
)

// Source says which channel produced a ledger row.
const (
	SourceMCP      = "mcp"
	SourcePractice = "practice"
	SourceRound    = "round"
	SourceCoding   = "coding"
	SourceRevision = "revision"
	SourceMistake  = "mistake"
	SourceManual   = "manual"
	SourceBackfill = "backfill"
)

// Err types an AI client may attach to a miss.
const (
	ErrMisconception = "misconception"
	ErrForgot        = "forgot"
	ErrConfused      = "confused"
	ErrSyntax        = "syntax"
	ErrEdgeCase      = "edge_case"
	ErrOther         = "other"
)

const (
	// LevelMax is the top of the ladder: recall(0) explain(1) apply(2) debug(3) tradeoff(4).
	LevelMax = 4
	// StuckStreak consecutive misses make a point stuck.
	StuckStreak = 3
	// MasteryIntervalDays is the SM-2 interval a point needs to count as mastered.
	// Same threshold as mistakes.MasteredIntervalDays (asserted in rules_ext_test.go);
	// mistakes cannot be imported here because it sits above packages that will call Record.
	MasteryIntervalDays = 21
	// MasterySessions is how many distinct sessions the passes behind a mastery must span.
	MasterySessions = 2
	// MasteryMinWeight is the summed source weight of the passes since the last miss
	// (one per ladder rung, so at least 4): trusted passes clear it, self-reports (0.5 each) cannot.
	MasteryMinWeight = 2.5
	// KnownRecheckDays is when "I already know this" is asked once more.
	KnownRecheckDays = 90
	// TaughtRecheckDays is when a freshly taught point gets its recall check.
	TaughtRecheckDays = 1
	// RollupEvery folds the error signatures into one rollup every this many attempts.
	RollupEvery = 8
	// ClockSkew is how far before recorded_at a client-supplied occurred_at may be.
	ClockSkew = 24 * time.Hour
	// CanaryPassDays is the cluster interval floor after a passed canary.
	CanaryPassDays = 30
	// CanaryDrillPoints is how many points of a cluster are drilled after a failed canary.
	CanaryDrillPoints = 3

	maxSigRunes    = 120
	maxRollupRunes = 200
	startEase      = 2.5
	hoursPerDay    = 24
)

// Quality bands of a grader score, matching the 70% bar in interviewprep/report.go.
const (
	scoreBandMiss = 40
	scoreBandOK   = 70
	scoreBandGood = 90
)

// QualityFromScore maps a 0-100 score onto SM-2's 0-3 quality.
func QualityFromScore(score int) int {
	switch {
	case score < scoreBandMiss:
		return 0
	case score < scoreBandOK:
		return 1
	case score < scoreBandGood:
		return 2
	default:
		return 3
	}
}

// SourceWeight is how far a channel's judgement is trusted: in-app graded 1.0,
// MCP 0.8, everything self-reported 0.5.
func SourceWeight(source string) float64 {
	switch source {
	case SourcePractice, SourceRound, SourceCoding, SourceRevision:
		return 1.0
	case SourceMCP:
		return 0.8
	default:
		return 0.5
	}
}

// ClampOccurred keeps a client clock inside [recorded-24h, recorded]; zero means now.
func ClampOccurred(occurred, recorded time.Time) time.Time {
	switch {
	case occurred.IsZero() || occurred.After(recorded):
		return recorded
	case occurred.Before(recorded.Add(-ClockSkew)):
		return recorded.Add(-ClockSkew)
	default:
		return occurred
	}
}

// Attempt is one ledger row as the fold sees it.
type Attempt struct {
	Outcome    Outcome
	Level      int // ladder level the question was asked at
	Quality    int
	Source     string
	Session    string // conn_id; rows without one are grouped by UTC day
	ErrType    string
	ErrSig     string
	OccurredAt time.Time
	Voided     bool
}

// State is the fold of a point's ledger plus its spaced-repetition schedule.
type State struct {
	Level       int       `json:"level"`
	Status      Status    `json:"status"`
	MissStreak  int       `json:"miss_streak"`
	Hits        int       `json:"hits"`
	Misses      int       `json:"misses"`
	LastErrType string    `json:"last_err_type"`
	LastErrSig  string    `json:"last_err_sig"`
	Rollup      string    `json:"rollup"`
	LastSeenAt  time.Time `json:"last_seen_at"`
	Attempts    int       `json:"attempts"` // live (non-voided) rows since the last reset

	IntervalDays int       `json:"interval_days"`
	Repetitions  int       `json:"repetitions"`
	EaseFactor   float64   `json:"ease_factor"`
	DueAt        time.Time `json:"due_at"` // zero: nothing scheduled (new, suppressed)
}

type sigAt struct {
	idx int
	sig string
}

// acc is the running fold.
type acc struct {
	State
	suppressed   bool
	taught       bool
	known        bool
	fixed        bool
	openMiss     bool
	missLevel    int
	runSessions  map[string]struct{}
	runWeight    float64
	sigs         []sigAt
	attemptCount int
}

func newAcc() *acc {
	return &acc{
		State:       State{Status: StatusNew, IntervalDays: 1, EaseFactor: startEase},
		runSessions: map[string]struct{}{},
	}
}

func (a *acc) clearRun() {
	a.runSessions = map[string]struct{}{}
	a.runWeight = 0
}

func (a *acc) schedule(t time.Time, days int) { a.DueAt = t.AddDate(0, 0, days) }

// Fold rebuilds a point's state from its ledger rows. Order of the input does
// not matter (rows are sorted by OccurredAt, ties keep input order), voided rows
// are skipped, and now only decides whether a mastery has decayed.
func Fold(attempts []Attempt, now time.Time) State {
	rows := make([]Attempt, 0, len(attempts))
	for _, at := range attempts {
		if !at.Voided {
			rows = append(rows, at)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].OccurredAt.Before(rows[j].OccurredAt) })

	a := newAcc()
	for _, at := range rows {
		a.apply(at)
	}
	a.finish(now)
	return a.State
}

func (a *acc) apply(at Attempt) {
	if at.Outcome == OutcomeReset {
		*a = *newAcc()
		a.LastSeenAt = at.OccurredAt
		return
	}
	a.attemptCount++
	a.Attempts = a.attemptCount
	a.LastSeenAt = at.OccurredAt

	switch at.Outcome {
	case OutcomeSuppress:
		a.suppressed = true
		a.DueAt = time.Time{}
	case OutcomeTaught:
		a.taught, a.known = true, false
		a.Level, a.MissStreak = 0, 0
		a.IntervalDays, a.Repetitions = 1, 0
		a.clearRun()
		a.schedule(at.OccurredAt, TaughtRecheckDays)
	case OutcomeKnown:
		a.known, a.taught = true, false
		a.openMiss, a.MissStreak = false, 0
		a.clearRun()
		a.schedule(at.OccurredAt, KnownRecheckDays)
	case OutcomeHit:
		a.taught, a.known = false, false
		a.Hits++
		a.applyHit(at)
	case OutcomeMiss:
		a.taught, a.known = false, false
		a.Misses++
		a.applyMiss(at)
	}
}

func (a *acc) sm2(at Attempt, quality int) {
	a.IntervalDays, a.Repetitions, a.EaseFactor = srs.SM2(a.IntervalDays, a.Repetitions, a.EaseFactor, quality)
	a.schedule(at.OccurredAt, a.IntervalDays)
}

func (a *acc) applyMiss(at Attempt) {
	q := min(at.Quality, 1)
	a.MissStreak++
	a.openMiss, a.missLevel, a.fixed = true, at.Level, false
	a.LastErrType, a.LastErrSig = at.ErrType, TruncateRunes(at.ErrSig, maxSigRunes)
	if a.LastErrSig != "" {
		a.sigs = append(a.sigs, sigAt{idx: a.attemptCount, sig: a.LastErrSig})
	}
	if q == 0 && a.Level > 0 {
		a.Level--
	}
	a.clearRun()
	a.sm2(at, q)
}

func (a *acc) applyHit(at Attempt) {
	if at.Quality < 2 {
		// A weak hit: a guess or a stumble. It never raises the level or resets a miss streak.
		if at.Quality == 0 && a.Level > 0 {
			a.Level--
		}
		a.sm2(at, at.Quality)
		return
	}
	if at.Level >= a.Level {
		a.Level = min(a.Level+1, LevelMax)
	}
	a.MissStreak = 0
	if a.openMiss && at.Level > a.missLevel {
		a.openMiss, a.fixed = false, true
	}
	a.runSessions[sessionOf(at)] = struct{}{}
	a.runWeight += SourceWeight(at.Source)
	a.sm2(at, at.Quality)
}

func sessionOf(at Attempt) string {
	if at.Session != "" {
		return at.Session
	}
	return at.OccurredAt.UTC().Format("2006-01-02")
}

// finish derives status and rollup once every row is applied.
func (a *acc) finish(now time.Time) {
	a.Status = a.status(now)
	a.Rollup = a.rollup(a.Status == StatusMastered)
	if a.suppressed {
		a.DueAt = time.Time{}
	}
}

func (a *acc) status(now time.Time) Status {
	switch {
	case a.suppressed:
		return StatusSuppressed
	case a.taught:
		return StatusTaught
	case a.MissStreak >= StuckStreak:
		return StatusStuck
	case a.openMiss:
		return StatusGap
	case a.known:
		return StatusKnown
	case a.mastered(now):
		return StatusMastered
	case a.fixed:
		return StatusFixed
	case a.attemptCount == 0:
		return StatusNew
	default:
		return StatusLearning
	}
}

// mastered: top level, passes from at least two sessions with enough trusted
// weight, a long interval, and not overdue for a whole interval divided by lapses.
// Decay drops the status only; the level is kept.
func (a *acc) mastered(now time.Time) bool {
	if a.Level < LevelMax || len(a.runSessions) < MasterySessions ||
		a.runWeight < MasteryMinWeight || a.IntervalDays < MasteryIntervalDays {
		return false
	}
	if a.DueAt.IsZero() || !now.After(a.DueAt) {
		return true
	}
	overdueDays := now.Sub(a.DueAt).Hours() / hoursPerDay
	return overdueDays*float64(1+a.Misses) < float64(a.IntervalDays)
}

// rollup folds the error signatures into one short line: every attempt when
// full, otherwise up to the last RollupEvery checkpoint. Newest first, deduped.
func (a *acc) rollup(all bool) string {
	limit := a.attemptCount - a.attemptCount%RollupEvery
	if all {
		limit = a.attemptCount
	}
	seen := map[string]struct{}{}
	var parts []string
	for i := len(a.sigs) - 1; i >= 0; i-- {
		s := a.sigs[i]
		if s.idx > limit {
			continue
		}
		if _, dup := seen[s.sig]; dup {
			continue
		}
		seen[s.sig] = struct{}{}
		parts = append(parts, s.sig)
	}
	return TruncateRunes(strings.Join(parts, "; "), maxRollupRunes)
}

func TruncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// Prefs are a learner's review preferences, stored in user_profiles.learning.
type Prefs struct {
	DailyReviewCap      int    `json:"daily_review_cap"`
	SessionTargets      int    `json:"session_targets"`
	MaxConsecutiveFails int    `json:"max_consecutive_fails"`
	ReturningAfterDays  int    `json:"returning_after_days"`
	NotebookView        string `json:"notebook_view"`
	NotebookGroup       string `json:"notebook_group"`
}

// DefaultPrefs are used for every field a learner has not set.
func DefaultPrefs() Prefs {
	return Prefs{DailyReviewCap: 20, SessionTargets: 5, MaxConsecutiveFails: 2, ReturningAfterDays: 60, NotebookView: ViewEdit, NotebookGroup: GroupSubject}
}

// Bounds of each preference.
const (
	maxDailyReviewCap     = 200
	maxSessionTargets     = 20
	maxConsecutiveFails   = 10
	maxReturningAfterDays = 365
	minReturningAfterDays = 7
	minPositivePreference = 1
)

// WithDefaults fills every unset (zero) field from DefaultPrefs.
func (p Prefs) WithDefaults() Prefs {
	d := DefaultPrefs()
	if p.DailyReviewCap == 0 {
		p.DailyReviewCap = d.DailyReviewCap
	}
	if p.SessionTargets == 0 {
		p.SessionTargets = d.SessionTargets
	}
	if p.MaxConsecutiveFails == 0 {
		p.MaxConsecutiveFails = d.MaxConsecutiveFails
	}
	if p.ReturningAfterDays == 0 {
		p.ReturningAfterDays = d.ReturningAfterDays
	}
	if p.NotebookView == "" {
		p.NotebookView = d.NotebookView
	}
	if p.NotebookGroup == "" {
		p.NotebookGroup = d.NotebookGroup
	}
	return p
}

// Validate checks the bounds of every set field; zero means "use the default".
func (p Prefs) Validate() error {
	check := func(name string, v, lo, hi int) error {
		if v != 0 && (v < lo || v > hi) {
			return fmt.Errorf("%w: %s must be between %d and %d", ErrInvalid, name, lo, hi)
		}
		return nil
	}
	if err := p.validateNotebook(); err != nil {
		return err
	}
	for _, err := range []error{
		check("daily_review_cap", p.DailyReviewCap, minPositivePreference, maxDailyReviewCap),
		check("session_targets", p.SessionTargets, minPositivePreference, maxSessionTargets),
		check("max_consecutive_fails", p.MaxConsecutiveFails, minPositivePreference, maxConsecutiveFails),
		check("returning_after_days", p.ReturningAfterDays, minReturningAfterDays, maxReturningAfterDays),
	} {
		if err != nil {
			return err
		}
	}
	return nil
}

// validateNotebook is the one notebook-preference check, shared by the profile
// learning blob and SaveNotebookPrefs; empty means "use the default".
func (p Prefs) validateNotebook() error {
	if p.NotebookView != "" && !slices.Contains(notebookViews, p.NotebookView) ||
		p.NotebookGroup != "" && !slices.Contains(notebookGroups, p.NotebookGroup) {
		return fmt.Errorf("%w: view must be one of %s and group one of %s", ErrInvalid,
			strings.Join(notebookViews, ", "), strings.Join(notebookGroups, ", "))
	}
	return nil
}

// Candidate is one point as the ranking sees it.
type Candidate struct {
	Ref          int
	Cluster      string
	Status       Status
	Level        int
	IntervalDays int
	DueAt        time.Time
	Importance   int        // user_paths.importance 1-3, 0 counts as the default 2
	GoalDate     *time.Time // user_paths.goal_date
}

const (
	defaultImportance = 2
	goalHorizonDays   = 90
	goalBoost         = 3.0
	maxOverdueFactor  = 5.0
	gapBonus          = 1.0
)

// Rank is overdueness x goal weight + a bonus for gap and stuck points. Overdueness
// is days late over the interval (capped); the goal weight grows from importance
// to 4 x importance as goal_date nears. Higher asks first.
func Rank(c Candidate, now time.Time) float64 {
	if c.Status == StatusSuppressed {
		return -1
	}
	imp := float64(c.Importance)
	if c.Importance == 0 {
		imp = defaultImportance
	}
	weight := imp
	if c.GoalDate != nil {
		left := c.GoalDate.Sub(now).Hours() / hoursPerDay
		weight = imp * (1 + goalBoost*(1-clamp01(left/goalHorizonDays)))
	}
	over := 0.0
	if !c.DueAt.IsZero() && now.After(c.DueAt) {
		over = min(now.Sub(c.DueAt).Hours()/hoursPerDay/float64(max(c.IntervalDays, 1)), maxOverdueFactor)
	}
	rank := over * weight
	if c.Status == StatusGap || c.Status == StatusStuck {
		rank += gapBonus
	}
	return rank
}

func clamp01(v float64) float64 { return max(0, min(1, v)) }

// Ranked returns the non-suppressed candidates, best first.
func Ranked(cands []Candidate, now time.Time) []Candidate {
	ranked := make([]Candidate, 0, len(cands))
	for _, c := range cands {
		if c.Status != StatusSuppressed {
			ranked = append(ranked, c)
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool { return Rank(ranked[i], now) > Rank(ranked[j], now) })
	return ranked
}

// Room is how many points may still be asked now: SessionTargets, never beyond
// what is left of the daily cap.
func Room(p Prefs, reviewedToday int) int {
	p = p.WithDefaults()
	return max(min(p.SessionTargets, p.DailyReviewCap-reviewedToday), 0)
}

// Select returns the points to review now, best first: ranked, never suppressed,
// at most Room.
func Select(cands []Candidate, p Prefs, reviewedToday int, now time.Time) []Candidate {
	ranked := Ranked(cands, now)
	return ranked[:min(Room(p, reviewedToday), len(ranked))]
}

// NextIndex picks which of the still-unasked, rank-ordered candidates to ask
// next. After MaxConsecutiveFails misses in a row the next one is an easy win:
// the lowest-level point that is not already failing. Otherwise the best-ranked.
// -1 when nothing is left.
func NextIndex(remaining []Candidate, consecutiveFails int, p Prefs) int {
	if len(remaining) == 0 {
		return -1
	}
	p = p.WithDefaults()
	if consecutiveFails < p.MaxConsecutiveFails {
		return 0
	}
	best := -1
	for i, c := range remaining {
		if c.Status == StatusGap || c.Status == StatusStuck {
			continue
		}
		if best < 0 || c.Level < remaining[best].Level {
			best = i
		}
	}
	if best < 0 {
		return 0
	}
	return best
}

// IsReturning is true when the learner has been away for ReturningAfterDays or longer.
func IsReturning(lastSeen, now time.Time, p Prefs) bool {
	if lastSeen.IsZero() {
		return false
	}
	return now.Sub(lastSeen) >= time.Duration(p.WithDefaults().ReturningAfterDays)*hoursPerDay*time.Hour
}

// CanaryInterval is a cluster's review interval after its canary question: a
// pass lifts it to at least CanaryPassDays and skips the rest of the cluster; a
// fail keeps it and drills CanaryDrillPoints now.
func CanaryInterval(current int, pass bool) (days int, skipRest bool) {
	if pass {
		return max(current, CanaryPassDays), true
	}
	return current, false
}
