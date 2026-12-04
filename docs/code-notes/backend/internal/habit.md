# backend/internal/habit

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) Create`

Create handles POST /api/habits

### `func (Handler) Delete`

Delete handles DELETE /api/habits/{habitID}

### `func (Handler) Update`

Update handles PATCH /api/habits/{habitID} — a partial update of color,
icon, and/or tags (whichever fields the body includes).

### `func (Handler) List`

List handles GET /api/habits?from=YYYY-MM-DD&to=YYYY-MM-DD — the caller's
habits plus every completion whose period overlaps the range.

### `func (Handler) SetCompletion`

SetCompletion handles PUT /api/habits/{habitID}/completions/{period}

### `func (Handler) ClearCompletion`

ClearCompletion handles DELETE /api/habits/{habitID}/completions/{period}

### `func (Handler) SetCompletionMetadata`

SetCompletionMetadata handles PUT /api/habits/{habitID}/completions/{period}/metadata

## models.go

### `type Cadence`

Cadence determines which section of the tracker a habit renders in and how
its period_start values are aligned: a day for daily, the Monday of that
ISO week for weekly, the 1st of the month for monthly.

### `type HabitType`

HabitType selects which structured entry form (if any) renders below the
habit grid when a habit is clicked. Generic habits have no form — just the
plain done/not-done grid, same as before this feature existed. The
built-in types (gym/sleep/reading) have a fixed field set defined in
builtinMetadataFields (service.go); Custom's fields are user-defined per
habit via CustomFields below.

### `type CustomFieldKind`

CustomFieldKind is the input shape for one field of a "custom" habit's
entry form — the same five kinds the built-in types (gym/sleep/reading)
render with, just picked by the user instead of hardcoded per type.

### `type CustomField`

CustomField is one entry-form field of a "custom" habit. Key is what
metadata is keyed by (must be unique within the habit); Label is what the
form shows.

### `type Color`

Color is one slot in the fixed 8-hue categorical palette habits render
with (daily wheel wedges, weekly checkboxes, monthly checkboxes). A new
habit is assigned the next slot in this order, rotating; the user can
change it afterward via UpdateRequest. Free-form hex is deliberately
not supported — the fixed set keeps every combination CVD-safe.

### `var ColorPalette`

ColorPalette is the fixed assignment order — also mirrored as the literal
SQL array in Repo.Create so a new habit's default color is computed in
the same INSERT that picks its sort_order.

### `var IconOptions`

IconOptions is the curated set a habit's icon may be set to — kept in sync
with frontend/lib/habits/icons.ts and the habits_icon_check DB constraint.
"" is always valid too: it means "no override," so the UI falls back to
the type/cadence icon (see HABIT_TYPE_ICON / CADENCE_ICON on the frontend).

### `const maxCustomIconRunes`

maxCustomIconRunes caps a non-curated icon value (an emoji typed via the
OS/Android keyboard picker rather than picked from IconOptions) — not
validating "is this really an emoji" (no stdlib support for that, and
it's a purely decorative field), just bounding length as an abuse guard.
Mirrored by the habits_icon_check DB CHECK.

### `type Habit`

TargetCount and Weekdays together select a weekly habit's tracking mode —
mutually exclusive, enforced in Service.Create's validateWeeklyOptions:
  - TargetCount > 1, Weekdays empty: "any N times a week" — the weekly
    wedge accumulates check-ins up to TargetCount within one period.
  - Weekdays non-empty, TargetCount == 1: "specific weekdays" — completion
    is tracked per calendar day, same as a daily habit, but only on the
    chosen weekdays. Values are Sunday=0..Saturday=6, matching Go's
    time.Weekday so no translation is needed against mondayOfWeek.

Daily and monthly habits always carry TargetCount 1 and empty Weekdays.

Icon overrides the type/cadence default when non-empty — one of
IconOptions. Tags are free-form, user-defined categories used to
filter the tracker (see Service.normalizeTags for the cap/dedup
rules); neither persists any history beyond the habit row itself.

### `type UpdateRequest`

UpdateRequest partially updates a habit's appearance/organization — the
only attributes changeable after creation. Each field is a pointer so a
caller can change just one (e.g. the color picker only ever sends Color)
without clobbering the others; nil means "leave unchanged."

### `type Completion`

Completion is a single checked-off period for a habit. PeriodStart is
formatted "2006-01-02" — a plain date, not a timestamp. Count is always 1
except for an "any N times a week" habit, where it tracks how many of the
habit's TargetCount check-ins have landed in this period.

### `type SetMetadataRequest`

SetMetadataRequest is the body of PUT .../completions/{period}/metadata.

### `type MonthView`

MonthView is everything the tracker needs to render one viewed month: the
user's habits plus every completion whose period overlaps that month
(including a weekly row whose Monday falls in the prior month but whose
week still spans into this one).

## repo.go

### `type DBTX`

DBTX is the query surface shared by the pool and an in-flight transaction,
so the *Tx repo variants run the same SQL inside a caller's transaction.

### `func (Repo) Create`

Create inserts a habit, appending it after the user's existing habits and
assigning it the next slot in the fixed color palette (rotating by how
many habits the user already has) so a freshly added habit never lands on
the same color as the one before it.

### `func (Repo) CreateTx`

CreateTx is Create inside the caller's transaction.

Weekdays defaults to a non-nil empty slice so pgx encodes it as '{}'
rather than NULL against the NOT NULL column.

### `func (Repo) Get`

Get returns a user-owned habit. Returns ErrNotFound if it doesn't exist or
belongs to another user.

### `func (Repo) GetTx`

GetTx is Get inside the caller's transaction.

### `func (Repo) Update`

Update applies whichever fields of req are non-nil to a user-owned habit —
each field its own single-column UPDATE, scoped to this one row, so
changing a habit's color/icon/tags today never touches any other habit's
row or any completions row (past months stay exactly as they were).
Returns ErrNotFound if the habit doesn't exist or belongs to another user.

### `func (Repo) Delete`

Delete removes a user-owned habit and its completions in one transaction.
Returns ErrNotFound when the habit does not exist or belongs to another user.

### `func (Repo) ListForRange`

ListForRange returns userID's habits, ordered for display, and every
completion of theirs whose occurred_on falls within [rangeStart, rangeEnd].

### `func (Repo) owned`

owned reports whether habitID exists and belongs to userID.

### `func (Repo) SetCompletion`

SetCompletion adds one check-in to periodStart for a user-owned habit.
Idempotent past the habit's target_count — an "any N times a week" habit
caps its count there instead of growing unbounded, and a target_count-1
habit (daily/monthly/specific-weekday weekly) behaves exactly as a plain
presence check always did. Returns ErrNotFound if the habit doesn't exist
or belongs to another user.

### `func (Repo) SetCompletionTx`

SetCompletionTx is SetCompletion inside the caller's transaction.

### `func (Repo) GetCompletion`

GetCompletion returns periodStart's completion of a user-owned habit; ErrNotFound when the
period is unmarked or the habit isn't userID's.

### `func (Repo) RestoreCompletion`

RestoreCompletion puts periodStart back to a GetCompletion snapshot: before nil deletes the
row, otherwise its count and metadata are written back. ErrNotFound if the habit isn't userID's.

### `func (Repo) ClearCompletion`

ClearCompletion unmarks periodStart for a user-owned habit. Idempotent —
clearing an already-unmarked period is a no-op. Returns ErrNotFound if the
habit doesn't exist or belongs to another user.

### `func (Repo) UpsertCompletionMetadata`

UpsertCompletionMetadata saves periodStart's structured entry for a
user-owned habit. If the period has no completion row yet, one is created
with count=1 — saving an entry (e.g. today's workout) also checks the
habit off for that day, same as clicking its grid cell would. Returns
ErrNotFound if the habit doesn't exist or belongs to another user.

### `func (Repo) UpsertCompletionMetadataTx`

UpsertCompletionMetadataTx is UpsertCompletionMetadata inside the caller's
transaction.

## routes.go

### `type Router`

Router wires the habit domain into the main chi router.

### `func New`

New builds the habit Router with its full dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts habit endpoints under the caller's authenticated
group. The caller must have already applied requireAuth + requireCSRF middleware.

## service.go

### `var builtinMetadataFields`

builtinMetadataFields is the fixed field set for each non-custom,
non-generic habit type — the server-side mirror of frontend/lib/habits/
type-schemas.ts, so metadata is validated even if a client sends something
the UI would never produce. Kind drives how a caller outside this package
(the diary AI-analysis prompt) should format an extracted value.

### `func FieldsForHabit`

FieldsForHabit returns h's structured entry-form field set — the built-in
schema for gym/sleep/reading, h.CustomFields for a custom habit, or nil for
generic (no form). Exported so the diary AI-analysis prompt (which needs
each habit's fields, not just its name/cadence, to extract structured
details like a sleep habit's start/end time) can build its own vocabulary
without duplicating this schema.

### `func (Service) CreateTx`

CreateTx is Create inside the caller's transaction.

### `func validateCreate`

validateCreate normalizes and validates req at the input boundary.

### `func normalizeTags`

normalizeTags trims each tag, drops empties, caps length, and dedupes
case-insensitively (keeping the first-seen casing) — the filter chips key
off lowercase, so "Health" and "health" on one habit would otherwise
render as two indistinguishable chips.

### `func validateCustomFields`

validateCustomFields enforces a non-empty, size-capped, key-unique field
set for a "custom" habit — the entry form's schema comes straight from
this array, so an invalid one would produce a broken or duplicate form.

### `func allowedMetadataKeys`

allowedMetadataKeys returns the set of metadata keys a habit's type
permits, or ErrHabitHasNoFields if it has none (generic, or an unknown
stored type).

### `func validateWeeklyOptions`

validateWeeklyOptions enforces that TargetCount and Weekdays only ever
apply to a weekly habit, and that the two weekly modes never combine —
"any N times a week" (TargetCount > 1) and "specific weekdays" (Weekdays
non-empty) are alternatives, not stackable settings.

### `func (Service) Get`

Get returns a user-owned habit — exported alongside Delete/Update so
callers outside this package (the MCP tool layer's before-state snapshots)
can read a single habit without reaching into Repo directly.

### `func (Service) Update`

Update validates and applies a partial change to a habit's color, icon,
and/or tags — see UpdateRequest and Repo.Update for why changing these
"current" attributes never rewrites any other completions row, so
previous months' tracking data stays exactly as it was.

### `func (Service) MonthView`

MonthView parses month ("2026-08") and returns every habit plus every
completion whose period overlaps that month — including a weekly row whose
Monday falls in the prior month but whose week still spans into this one.

### `const maxRangeDays`

maxRangeDays bounds GET /api/habits?from=&to= so one read stays small.

### `func (Service) ListRange`

ListRange returns the user's habits plus every completion whose period
overlaps [from, to] (YYYY-MM-DD, inclusive).

### `func (Service) listRange`

listRange widens the start to that week's Monday so a weekly completion
whose period began before start but overlaps it is included.

### `func (Service) SetCompletionTx`

SetCompletionTx is SetCompletion inside the caller's transaction.

### `func (Service) GetCompletion`

GetCompletion returns one period's completion; ErrNotFound when it is unmarked.

### `func (Service) RestoreCompletion`

RestoreCompletion puts one period back to a GetCompletion snapshot (nil = unmarked).

### `func (Service) SetCompletionMetadata`

SetCompletionMetadata saves periodStart's structured entry for a
user-owned habit, after checking every submitted key against that habit's
type schema (built-in fields for gym/sleep/reading, CustomFields for
custom) — the jsonb column itself doesn't constrain shape, so this is the
actual input-boundary validation.

### `func (Service) SetCompletionMetadataTx`

SetCompletionMetadataTx is SetCompletionMetadata inside the caller's
transaction.

### `func mondayOfWeek`

mondayOfWeek returns the Monday on or before d — the ISO week start. A
month that doesn't start on Monday needs this so the weekly section's first
row (shared with the tail of the previous month) is still included.

days since Monday; Sunday=0 -> 6

## service_test.go

### `func TestMondayOfWeek`

Saturday -> preceding Monday

already a Monday

Sunday -> preceding Monday
