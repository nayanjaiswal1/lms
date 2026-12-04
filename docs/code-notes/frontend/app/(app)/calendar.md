# frontend/app/(app)/calendar

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## agenda-day-group.tsx

### `export function AgendaDayGroup({ day, events, currentUserId, isToday, onEventClick, onT...`

One day of a list view: a tear-off date stub on the left, that day's rows on the right.

## agenda-view.tsx

### `tasksOnly?: boolean;`

"My Tasks" mode — filters to event_type: "task" and sorts each day's
rows by priority (urgent first) ahead of start time, instead of the
default chronological-only agenda ordering.

## calendar-grid.tsx

### `eventDetail: CalendarEventDetail | null;`

GET /events (list) never includes attendees, so the side panel fetches
the attendee-enriched detail separately (see handleEventClick) and it
lives here, keyed by event id, rather than being assumed present on the
list-loaded CalendarEvent.

### `attendees: exists`

Merge rather than replace: the RSVP endpoint only returns
{event_id, user_id, role, rsvp_status} — no name/email — so a
full replace would blank out the name already loaded from
GET /events/{id}.

### `const detailFetchedForRef = React.useRef<string | null>(null);`

Tracks which event id the attendee-enriched detail has already been
fetched for. selectedEventId can become non-null two ways — a grid
click (handleEventClick) or the URL already carrying ?event=<id> on
first load (e.g. the dashboard's "Upcoming" widget link) — so the fetch
is triggered here, once per id, rather than only from the click handler,
otherwise a direct link would open the panel with attendees stuck on
"loading" forever.

### `function handleToggleTasksOnly() {`

The task list only renders in agenda view (see AgendaView's tasksOnly
prop below) — turning the filter on also switches there so the toggle
always shows something.

### `const tab = window.open("", "_blank");`

Open the tab synchronously, in the same tick as the click, then
navigate it once the token URL resolves — window.open() called after
an await has crossed the async gap and loses the click's user-gesture
status, so popup blockers silently swallow it in most browsers.

## calendar-header.tsx

### `showSessions: boolean;`

The Sessions tab only exists when session booking is on for the org and the user.

### `export function CalendarHeader({ active, showSessions }: CalendarHeaderProps) {`

Title and the Calendar | My sessions tabs; each tab is its own route (/calendar, /calendar/sessions).

## calendar-math.ts

### `import type { CalendarView } from "@/lib/calendar/types";`

─────────────────────────────────────────────
Pure date math for the calendar grid — native Date only, no date library.
All functions operate in the browser's local time zone; events arrive from
the API as UTC ISO strings and `new Date(iso)` + local getters/setters
already convert correctly, so no manual timezone conversion is needed.
─────────────────────────────────────────────

### `function startOfWeek(date: Date): Date {`

Weeks start on Sunday.

### `export function getMonthGridDays(anchor: Date): Date[] {`

42-day (6-week) grid for the month view, including the leading/trailing
days borrowed from adjacent months so every week row is complete.

### `export function rangeForView(view: CalendarView, anchor: Date): { from: Date; to: Date } {`

The [from, to) UTC range to request from the API for a given view. Month
requests the full 6-week grid so borrowed adjacent-month days render too;
agenda requests a rolling 30-day window.

### `const endLabel = sameMonth`

{day, year} with no month is an ambiguous combination — Chrome's Intl
formatter falls back to a verbose "(day: 11)" rendering for it — so
the same-month case is built from primitives instead of Intl.

### `export function dateAtMinutes(dayStart: Date, minutes: number): Date {`

Builds a local Date at `dayStart`'s calendar day, at `minutes` past midnight.

### `export function toTimeInputValue(date: Date): string {`

"HH:mm" for an <input type="time"> value.

### `export function withTimeOfDay(base: Date, timeValue: string): Date {`

base's calendar day at an "HH:mm" time-of-day.

## calendar-toolbar.tsx

### `<div className="flex items-center gap-2">`

Row 1 — where you are + how to move.

### `<div className="flex flex-col gap-2 md:flex-row md:items-center">`

Row 2 — what you see. View switcher spans the full width on mobile.

## event-attendees.tsx

### `attendees: Attendee[] | null;`

null while GET /events/{id} is still loading.

## event-block.tsx

### `export function primaryLayerFor(event: CalendarEvent, currentUserId: string): CalendarL...`

Picks the first matching layer's swatch/badge so an event that belongs to
more than one layer (e.g. a mentor session that's also "mine") still gets
one consistent, legible color instead of blending several.

### `onToggleComplete?: (completed: boolean) => void;`

Task events only — presence of this prop (rather than event_type) is what
decides whether a checkbox renders, so non-task callers never pass it.

### `return (`

Checkbox sits beside (not inside) the row button so the two controls
are separate tab stops and the checkbox gets its own 44px hit area.
variant === "time" — absolutely positioned inside a day column.

### `<span className="w-full shrink-0 truncate font-semibold">{event.title}</span>`

shrink-0 on both lines: without it, a flex-col button shorter than
two line-heights (any event under ~30min at this PX_PER_HOUR)
squeezes each span's box toward zero instead of just clipping the
overflow, rendering the title as a near-invisible sliver.

## event-panel.tsx

### `attendees: Attendee[] | null;`

null while the attendee-enriched detail (GET /events/{id}) is still
loading — the list endpoint this event came from never includes it.

### `pendingInvites: EventInvite[] | null;`

Same loading-null window as attendees — sent invites nobody has accepted yet.

### `onEventChanged: (event: CalendarEvent) => void;`

Also used after a full edit save, not just a notes save — both just
patch the changed CalendarEvent into the parent's list.

### `onRefetchNeeded: () => void;`

Fired after a cancel or an edit save that may have detached a recurring
occurrence into a new event row — the parent just refetches the range
rather than trying to reconcile ids itself.

### `export function EventPanel({`

The parent renders this with `key={event.id}` so switching to a different
event fully remounts the panel — the notes draft below re-initializes from
props naturally via React's own reconciliation, with no useEffect needed.

### `<SheetContent`

Bottom sheet on phones (thumb-reachable, page stays visible above),
right-hand side panel from sm up.

## invite-form.tsx

### `const INVITE_ROLE_OPTIONS = ATTENDEE_ROLE_OPTIONS.filter((opt) => opt.value !== "owner");`

An external invite can only ever grant 'editor' or 'viewer' — the backend
rejects 'owner' here (IsValidInviteRole in backend/internal/calendar/models.go).

## month-view.tsx

### `{(isToday || isCreatingHere) && (`

Tints sit on an overlay: the grid's 1px gutters are the parent's
bg-border, so a translucent cell background would bleed it through.

### `{dayEvents.length > 0 && (`

Mobile: a dot per event (up to 3) — chips don't fit a 46px column.

### `<div className="flex flex-col gap-4 sm:hidden">`

Mobile: the grid only shows dots, so the month's events are listed
underneath as tappable rows.

## page.tsx

### `function parseAnchor(date?: string): Date {`

Outside the component so the render stays pure (react-hooks/purity).

## segmented-control.tsx

### `export function SegmentedControl<T extends string>({ label, value, options, onChange, c...`

Equal-width pill segments on a muted track — fills its row on mobile so
every segment stays a full 44px target.

## time-grid-header.tsx

### `const isCreatingHere = Boolean(creatingSlot && isSameDay(creatingSlot.day, day));`

Anchored here (the day header) rather than at the clicked slot inside
the scrollable grid below — that scrolls independently of the page, so
a popover anchored to a point inside it would scroll out of view (and
Radix would float it to wherever that now off-screen point maps to)
every time the user scrolled the day/week grid while creating.

## time-grid-view.tsx

### `const resizeOrigin = React.useRef<{ clientY: number; originEndMinutes: number; day: Dat...`

Transient DOM bookkeeping for the in-progress resize gesture — a ref, not
state, since only the *commit* needs a re-render (via onResizeMove →
parent reducer for the live preview height).

### `const scrollToNow = React.useCallback((el: HTMLDivElement | null) => {`

Callback ref (not an effect): on mount, scroll so the hour before "now"
sits at the top instead of opening on midnight.

### `<div`

The "ember line": a faint rule across every day plus a live time
pill in the gutter, so the current moment reads at a glance.

## use-now.ts

### `function getSnapshot(): Date {`

Same Date instance for the whole minute so useSyncExternalStore sees a
stable snapshot and only re-renders when the minute actually rolls over.

### `export function useNow(): Date | null {`

Current time, minute precision, ticking live. null during SSR/hydration so
"today" and the now-line never mismatch the server-rendered markup.
