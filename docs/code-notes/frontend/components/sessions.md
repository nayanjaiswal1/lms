# frontend/components/sessions

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## availability-day-row.tsx

### `export function AvailabilityDayRow({ control, index, label }: AvailabilityDayRowProps) {`

One weekday's row in the weekly grid: enable toggle, start/end time, slot length.

## availability-exceptions.tsx

### `if (data.kind === "open" && (!data.start_time || !data.end_time)) {`

An open (extra hours) override always needs a time range — the API
rejects an all-day opening. A blocked override may cover the whole day.

### `export function AvailabilityExceptions({ exceptions }: AvailabilityExceptionsProps) {`

One-off overrides — a blocked holiday or an extra open day outside the weekly grid.

## book-session-dialog.tsx

### `mentorId?: string;`

The mentor being booked. Omit only in group mode, where `mentors` lets
the scheduler choose which mentor runs the session.

### `studentId?: string;`

Set when a mentor is booking a session with a mentee — omit when a
student is booking a session with a mentor for themselves.

### `groupId?: string;`

Set to schedule for a whole group instead of one student. Group
sessions are permission-gated server-side and cost no credits, so the
credit gate below is skipped for them.

### `mentors?: { value: string; label: string }[];`

Mentor choices, group mode only — the scheduler is an admin/instructor
who is not necessarily the mentor running the session.

### `const [open, setOpen] = React.useState(false);`

Budget: exactly the 2 useState calls this component gets. `open` is the
dialog's own visibility; `pick` bundles the chosen mentor and slot, which
always change together (switching mentor invalidates the slot).

### `if (/credit/i.test(message)) {`

The backend has no machine-readable error code on this action result
(see ActionResult in lib/server/api.ts), so the insufficient-credits
case is told apart by its wording — see backend/internal/sessions/
handler.go's ErrInsufficientCredits message ("...session credits...").

### `if (!groupId && requireCredits && balance <= 0) {`

Group sessions are scheduled by staff and charge no student credits, so
the buy-credits gate applies to 1:1 booking only.

## cancel-session-dialog.tsx

### `const [withinCutoff] = useState(() => {`

Computed in a lazy initializer: Date.now is not pure, so it must not run
during render; the session record is refetched server-side, so a lazy
snapshot at mount matches the fresh data.

## credit-pack-card.tsx

### `export function CreditPackCard({ pack }: CreditPackCardProps) {`

One pack in the store. Money formatting reuses lib/money.ts's
formatMoney — price_cents is minor units of pack.currency (paise for an
INR deployment), and formatMoney already derives the right divisor from
Intl instead of assuming /100.

### `openRazorpayCheckout(checkout.client_params, {`

Credits are granted by the webhook, not this callback — refresh so the
balance shows once it lands (a second refresh covers webhook lag).

## credit-pack-manager.tsx

### `function PackFormDialog({ open, onOpenChange, pack, orgCurrency }: PackFormDialogProps) {`

Reused for both create and edit — stays mounted while the manager's table
is, so `values` (not `defaultValues`) re-syncs the form whenever the
caller points it at a different pack (or none, for "new").

## grant-credits-dialog.tsx

### `export function GrantCreditsDialog() {`

Admin-only: directly adjust a specific student's credit balance — support cases, manual corrections.

## reschedule-session-dialog.tsx

### `mentorId: string;`

Whose availability the new time is picked from — unchanged by a move.

### `export function RescheduleSessionDialog({`

Moves a scheduled session to another open slot. The backend allows this for
the mentor or the student on the session, only while it is still scheduled,
and it carries the calendar event across to the new time.

## session-feedback-form.tsx

### `const [canTakeFeedback] = useState(() => status !== "cancelled" && new Date(endsAt).get...`

Defensive guard — the parent already decides whether to render this
form, but a session that hasn't ended yet or was cancelled never takes
feedback even if a caller forgets the check. Computed in a lazy
initializer: Date.now is not pure, so it must not run during render; the
session record is refetched server-side, so a lazy snapshot at mount
matches the fresh data.

## session-feedback-list.tsx

### `terms: Terminology;`

The org's words for its roles (resolveTerminology).

## session-outcome-control.tsx

### `const [startPassed] = useState(() => status === "scheduled" && new Date(startsAt).getTi...`

Defensive guard — mirrors what the parent already checks: only a
scheduled session whose start time has passed can be closed out.
Computed in a lazy initializer: Date.now is not pure, so it must not run
during render; the session record is refetched server-side, so a lazy
snapshot at mount matches the fresh data.

## sessions-section.tsx

### `export async function SessionsSection({ currentUserId, when }: SessionsSectionProps) {`

Upcoming/past mentor sessions. Rendered on /calendar — callers gate on SESSION_BOOKING.

## slot-grid.tsx

### `export function SlotGrid({ slots, selected, loading, onSelect }: SlotGridProps) {`

Presentational grid of time-slot buttons for one day. Split out of
BookSessionDialog to keep that file under the 300-line component cap.

Taken slots are rendered disabled, not hidden — the mentor's day should
read as a real schedule with real gaps, not a suspiciously sparse list.

## slot-picker.tsx

### `function dateKey(d: Date): string {`

Local-calendar-day key (yyyy-mm-dd) — avoids the UTC date shift that
`toISOString().slice(0, 10)` would introduce for timezones behind UTC.

### `mentorId: string;`

Whose availability to show. Changing it reloads the current day.

### `onSelect: (slot: Slot | null) => void;`

Fires with the chosen slot, or null when the selection is cleared.

### `export function SlotPicker({ mentorId, onSelect }: SlotPickerProps) {`

The day strip + open-slot grid, shared by the booking and reschedule
dialogs. Owns which day is showing and which slot is picked; the parent
only needs the resulting slot.

### `const [view, setView] = React.useState<DayView>({`

One state object: picking a day clears the old slots and the selection,
so they always move together.

### `const latest = React.useRef("");`

Tracks the day/mentor pair the latest request was for, so a slow response
for a day the user has already navigated away from is discarded instead of
overwriting the newer results.

### `const loadDay = React.useCallback(`

Touches only this component's own state, never the parent's — so the
first-render kickoff below can't update another component mid-render.

### `if (latest.current !== token) return;`

A slow response for a day the user has already navigated away from
must not overwrite the newer results.

### `const loadedFor = React.useRef<string | null>(null);`

Fetch kicked off from the first render rather than useEffect,
which the frontend rules ban. The picker only ever mounts inside an open
dialog, so "on mount" is the correct trigger, and the ref guard keeps it
to once per mentor.

### `const kickoff = setTimeout(() => void loadDay(days[0].key), 0);`

Deferred to a task so the day/state reset inside loadDay never applies
synchronously during the effect.

## weekly-availability-editor.tsx

### `export function timeToMinutes(time: string): number {`

"09:30" → 570. Shared with availability-exceptions.tsx for its time-range fields.

### `export function minutesToTime(minutes: number): string {`

570 → "09:30".

### `const TIMEZONE_OPTIONS = (`

Platform enumeration, not app config — rung 4 of the ladder. Falls back to
just the viewer's own zone on runtimes without Intl.supportedValuesOf.

### `export function WeeklyAvailabilityEditor({ rules }: WeeklyAvailabilityEditorProps) {`

The whole week is replaced atomically on save — there is no per-row diff.
