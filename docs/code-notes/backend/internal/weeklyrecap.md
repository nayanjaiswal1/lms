# backend/internal/weeklyrecap

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

Handler serves the recap page's data.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the weekly and monthly recap and their CSV exports, gated on the same code as
the Revision area the recap sends learners back to (content.srs).

### `func (Handler) Get`

Get handles GET /api/me/weekly-recap?week=2026-W41 (default: the running
week) - the caller's own week only, scoped to their active org.

## render.go

### `const Subject`

Subject is the recap email subject.

### `var kindOrder`

kindOrder fixes the display order and labels of activity kinds; kinds
missing from it (e.g. highlight/mistake annotations) are not shown.

### `const keepPacePrompt`

keepPacePrompt closes every path block: the pace is the student's call, nothing is graded.

### `const weekWindow`

weekWindow is the number of days WeekSummary.DaysActive is counted over.

### `func Change`

Change words a count against last week's, e.g. "+3 vs last week".

### `func Render`

Render builds the plain-text body, matching the digest email's format.
pageURL is the in-app recap page the email ends with.

## service.go

### `type Stat`

Stat is one activity kind's count for the week next to the same-length span
before it, so "11 quizzes" can be read as better or worse than last week.

### `type Recap`

Recap is one user's week: the single shape the email and the
GET /api/me/weekly-recap page both render.

empty for the running week

### `func (Recap) HasContent`

HasContent reports whether a recap is worth sending: any activity in the
window or any active streak.

### `type Service`

Service builds recaps from the activity, habit and path stores.

### `func (Service) Build`

Build assembles the recap for the ISO week named by key as seen at now.
Path summaries are a live view of the user's current plan, so they are only
included for the running week.

Like-for-like: a part-way week is compared with the same part of the last one.

### `func stats`

stats lists the shown kinds that had activity this week, in display order.

## streak.go

### `package`

Package weeklyrecap builds the Sunday "your week" email: per-kind activity
counts for the last 7 days plus current habit streaks. This file and
render.go are pure (no I/O) so they unit-test without a database; the DB
reads live in activity.Repo.CountByKind and habit.Repo.ListForRange, and the
fan-out/worker jobs in internal/jobs/handlers.

### `const dateLayout, monthLayout, MaxStreakLookbackDays`

MaxStreakLookbackDays bounds both the completions fetch and the streak
walk; a streak longer than this reports as exactly this many periods.

### `func CurrentStreak`

CurrentStreak returns the number of consecutive completed periods of h
ending at today. The period still in progress never breaks a streak — a
daily habit not yet ticked today keeps yesterday's streak alive until
today ends. completions maps period_start ("2006-01-02") to its count.

  - daily, and weekly "specific weekdays": walks days backwards, skipping
    days the habit is not scheduled for.
  - weekly "any N times": walks Monday-based weeks, done at count >= TargetCount.
  - monthly: walks calendar months, done at any completion in the month.

### `func scheduledWeekdays`

every day

### `type HabitStreak`

HabitStreak is one habit's current streak, for rendering.

### `func Streaks`

Streaks returns the active (>0) streaks for habits, in input order.

## week.go

### `const weekDuration, isoWeekAnchorDay`

isoWeekAnchorDay is January 4th, always inside ISO week 1.

### `func WeekKey`

WeekKey is the ISO "year-week" key ("2026-W41") the recap page, email link
and job idempotency keys share.

### `func WeekStart`

WeekStart parses a WeekKey into the Monday 00:00 UTC that opens the week.
It rejects keys that are not a real ISO week (e.g. "2026-W54").

## month.go

### `type period`

One week or month and its neighbours; the weekly and monthly reports share everything below it.

### `func (period) window`

The running period is cut at now and compared with the same part of the one before. Months differ in length, so on
31 March the comparison stops at the end of February instead of counting days of March in both.

### `type MonthRecap`

The monthly report has no path summaries: those describe the last 7 days only.

### `func WriteCSV`

One row per measure for either period. Habit names are typed by the user, so they pass through the formula guard.

## weeklyrecap_test.go

### `var friday`

2026-10-09 is a Friday.

### `func TestCurrentStreak`

Mon, Wed, Fri

### `func TestWeekStart`

2027-01-01 still belongs to ISO week 53 of 2026.
