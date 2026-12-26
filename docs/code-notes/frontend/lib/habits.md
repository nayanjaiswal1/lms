# frontend/lib/habits

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## counts.ts

### `export function addCount(counts: ReadonlyMap<string, number>, key: string, delta: numbe...`

Returns counts with key moved by delta; a key at zero or below is dropped.

## dates.ts

### `export function daysInMonth(month: string): number {`

Calendar math shared by every Habit Tracker component. All dates are plain
"YYYY-MM-DD"/"YYYY-MM" strings computed in UTC so a server render and a
client render of the same month never disagree by a timezone offset.

### `export function todayInMonth(month: string, today: string): number | null {`

Today's day-of-month if `month` is the month currently in progress, else
null — drives the grid's "TODAY" column highlight.

### `export function elapsedDays(month: string, days: number, today: string): number {`

How many days of `month` have actually happened: every day for a month
already fully in the past, none for a month that hasn't started, and the
current day-of-month for the month in progress. A streak only counts cells
that have happened — without this cutoff, a habit done every day so far
this month would still show a broken streak because the remaining,
not-yet-lived days sit at count 0.

### `export function weekdayOfDay(month: string, day: number): number {`

Sunday=0..Saturday=6 — matches JS Date#getDay() and the backend's Go
time.Weekday, so a "specific weekdays" habit's stored values line up with
a given day-of-month with no translation on either side.

### `export function weekStarts(month: string): string[] {`

Every Monday whose week overlaps this month — mirrors the backend's
mondayOfWeek so a week straddling the month boundary lines up with what the
server actually stored, and renders as 5 or 6 columns depending on the month
(never hardcode 5 — some months span six Monday-weeks).

### `const offset = (day + 6) % 7`

Sunday = 0

### `export function weekDayRange(weekStart: string, month: string, daysInMonthCount: number...`

A week's Monday can fall in the previous month and its Sunday in the next
one (weekStarts intentionally keeps those raw, unclipped dates so they
match what the backend stored). For drawing a week as a wedge on the day-
indexed wheel, the span needs clipping to this month's day-of-month range.

## icons.ts

### `export const HABIT_ICONS: Partial<Record<string, LucideIcon>> = {`

Curated icon set a habit's icon may be set to — keys must match
backend/internal/habit/models.go's IconOptions and the habits_icon_check
DB constraint exactly. "" (no entry here) means "no override."
Partial (not Record<string, LucideIcon>) so indexing with an arbitrary
icon string — most are typed emoji, not a curated key — correctly types
as possibly-undefined instead of TS assuming every string key exists.

### `export const HABIT_ICON_OPTIONS = Object.entries(HABIT_ICONS).map(([value, Icon]) => ({...`

Every entry of the literal object above is actually defined — Partial only
matters for indexing with an arbitrary (non-curated) string below.

### `export const MAX_CUSTOM_ICON_LENGTH = 16;`

Soft UI cap on a typed-emoji icon — generous enough for a ZWJ family
sequence (multiple code points) without allowing someone to paste a
paragraph in. Backend's rune-count cap (8) is the authoritative limit;
this just keeps the input from looking broken before that round-trip.

### `export function customHabitIcon(icon: string): ResolvedHabitIcon | null {`

Looks up a habit's chosen override icon: a curated lucide component, a
typed emoji (any value that isn't a curated key), or null if there's no
override ("") — callers fall back to their own type/cadence-based default
icon in that case, so a habit created before this feature renders exactly
as it did before.

## summaries.ts

### `export type MetadataByKey = Map<string, Record<string, unknown>>;`

Shared by sleep-quality-chart / gym-performance-card — both derive their
numbers from real completions.metadata (see lib/habits/type-schemas.ts for
the field keys), never hardcoded sample data.

### `function parseTimeOfDay(value: unknown): number | null {`

"HH:MM" -> minutes since midnight, or null if unset/malformed.

### `function sleepHours(sleptAt: unknown, wokeUp: unknown): number | null {`

Duration from sleptAt to wokeUp, wrapping past midnight — a 22:30 -> 06:00
entry is 7.5h, not a negative span.

### `function parseWakes(value: unknown): number | null {`

"1"/"2" etc coerced from the number field; blank/non-numeric -> null so the
bar layer skips the day instead of drawing a false zero.

### `export function sleepSeriesForMonth(habit: Habit, month: string, metadata: MetadataByKe...`

One point per elapsed day of the month — future days are omitted rather
than plotted as zero, so the line only ever draws through days that could
actually have data.

### `export function latestSleepTimes(habit: Habit, month: string, metadata: MetadataByKey, ...`

Most recent elapsed day with both times recorded — the footer stat under
the chart, matching the mockup's "Sleep Start / Wake Up" row.

### `export function latestMetadataEntry(habit: Habit, month: string, metadata: MetadataByKe...`

Most recent elapsed day with any metadata recorded — type-agnostic, shared
by GymPerformanceCard and ReadingProgressCard.

### `export function sumNumericField(habit: Habit, month: string, metadata: MetadataByKey, t...`

Sum of a numeric field across every elapsed day of the month — e.g. total
pages read, for the "logged data adds up to something" view rather than
just the latest entry.

## type-schemas.ts

### `type FieldKind = "text" | "number" | "textarea" | "time" | "slider";`

Single source of truth for the habit-type system: which types exist, what
their entry form looks like, and how to build a zod schema for it. Used by
both the create-habit type picker (add-habit-inline.tsx) and the dynamic
entry form rendered below the grid (habit-entry-form.tsx) — mirrors the
backend's builtinMetadataFields in internal/habit/service.go, so a field
added here must be added there too.

### `const BUILTIN_FIELDS: Partial<Record<HabitType, FieldDef[]>> = {`

Built-in field sets — keys must match backend's builtinMetadataFields.

### `export function fieldsForHabit(habit: Pick<Habit, "type" | "custom_fields">): FieldDef[] {`

A custom habit's fields come from the habit itself (user-defined at
creation), everything else from the fixed BUILTIN_FIELDS map above.
Generic habits have no fields — fieldsForHabit returns [].

### `function zodForKind(kind: FieldKind) {`

Every field is optional — a day's journal entry can be filled in partially,
same as the mockup (some fields pre-filled, others blank).
A blank number/slider input preprocesses to undefined (field omitted from
the saved entry) rather than coercing "" -> 0, which would silently record
"0 sets"/"0 quality" for a field the user never touched.

### `export function slugifyFieldKey(label: string): string {`

Slug a custom field's label into a stable metadata key — e.g. "Mood Today"
-> "mood_today". Collisions (two fields with the same slug) are rejected
by the caller before submit.
