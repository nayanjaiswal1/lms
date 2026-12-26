# frontend/components/habits

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## daily-habit-wheel.tsx

### `export const CADENCE_ORDER: Record<Habit["cadence"], number> = { monthly: 0, weekly: 1,...`

Rings are ordered inner-to-outer by cadence — monthly and weekly nearest
the hole, daily as the outermost ring.

### `export const CADENCE_ICON: Record<Habit["cadence"], typeof Sun> = { daily: Sun, weekly:...`

Same glyph the add-habit cadence picker uses, repeated on each ring's own
label so a row reads as weekly/monthly at a glance instead of only
differing by how wide its wedges are.

### `endDay: number; // 1-indexed, inclusive`

1-indexed, inclusive

### `label: string;`

1-indexed, inclusive

### `interactive: boolean;`

False only for a "specific weekdays" habit's off days — rendered as a
dim, unclickable filler cell so the ring still reads as a full circle.

### `export function cellsForHabit(habit: Habit, month: string, days: number): WheelCell[] {`

Every ring shares the same day-of-month angular grid — a weekly or
monthly habit just merges several day-cells into one wider wedge instead
of getting its own angle scale, so its edges always land exactly on a day
spoke and week 1 always starts under day 1 in the notch.
Shared by the grid view (habit-grid.tsx) — same cadence-to-cells mapping,
just rendered as table columns with colSpan instead of SVG wedges.

### `const scheduled = new Set(habit.weekdays);`

"Specific weekdays" mode: one cell per calendar day, same grain as a
daily habit, but only the chosen weekdays are checkable.

### `const HOLE_RADIUS = 83;`

The canvas grows with the number of habits instead of squeezing them into
a fixed box — a fixed size forced ring thickness to shrink below a
readable floor once habit count grew, and clipped everything past it.
Ring thickness stays constant; radius (and everything derived from it)
grows outward instead.
Scaled up ~80% from the original calibration pass (was 46/22) — same
hole:ring-thickness ratio (~2.1), just a bigger wheel overall.

### `const RIM_MARGIN = 34; // room for day-number labels outside the outer ring`

reserved on the left for leader lines + labels

### `const GAP_ANGLE = 80;`

room for day-number labels outside the outer ring
The wheel isn't a full circle — a pie-slice notch is left open, same as the
reference planner page, and each habit's name-label is a leader line that
starts exactly where that ring's arc stops at the notch (so it visually
connects to its own ring) and runs out to the label text, rather than a
detached sidebar list. Angle 0 = 12 o'clock, increasing clockwise (see
polarToCartesian). Measured off the reference: ~80° wide, centered at 300°
(rotated toward upper-left, not symmetric due-west) — that asymmetry is
why the reference's bottom-left fan is visibly larger than a symmetric
notch would produce.

### `const SWEEP_ANGLE = 360 - GAP_ANGLE;`

upper edge of the notch — where labels attach, bordering the top fan

### `const LABEL_WIDTH = 200;`

Fixed instead of scaled to each habit's name length — a per-name width
made every row's leader line a different total length (a 1-char name's
line stopped right after the dot, a long name's ran much farther), which
broke the evenly-stepped cascade down the label column. Truncation
(`truncate` on the name span) already handles names that don't fit.

### `const MAX_STAGGER_MS = 400;`

Grid-line stagger grows with habit count × days in the month, so an
uncapped per-line delay made the draw-in reveal take several seconds on a
board with many habits. Capping the delay means later lines bunch up and
draw together past this point instead of trickling in one at a time.

### `let hasPlayedIntro = false;`

Month navigation remounts this component (see the `key={month}` on
HabitBoard's parent, needed so stale per-month state doesn't leak
across months) — without this flag every month click replayed the full
draw-in reveal instead of only playing it once per page load.

### `const GRID_LINE = "stroke-foreground/35";`

Grid ink — thin foreground-tinted lines on paper, like a printed polar
graph rather than a filled progress donut. Cell fill (fill-card / fill-primary)
carries no stroke of its own; every line is drawn once by this overlay so
ring and day boundaries stay a uniform width instead of doubling where two
wedges share an edge.
/25 read as barely-there against the journal paper's own texture — bumped
for legibility now that the wheel sits on that background everywhere, not
just a plain card.

### `const RING_LINE = "stroke-primary/70";`

Ring boundaries are the wheel's main structural lines (habit-row dividers) —
given the brand's primary (amber/"fire, progress") tint instead of plain
foreground gray, so they read as an intentional part of the progress wheel
rather than a neutral grid line, and stay visible over a "done" wedge fill.

### `const SEAM_OVERLAP = 0.25;`

Degrees each wedge is widened by on both radial edges so it overlaps its
neighbor instead of butting exactly against it — see the wedgePath call below.

### `editable: boolean;`

Recoloring and deleting are only wired up while this is true. Checking a
habit off is always allowed on an interactive cell (QA #816: the wheel looked
clickable but ignored taps outside edit mode).

### `const ringCount = Math.max(orderedHabits.length, 1);`

An empty wheel still draws one guide ring (like the printed template) so
the grid is visible before the first habit exists, not a blank circle.

### `const SIZE_W = CENTER_X + gridOuterRadius + sideMargin;`

Mirrors the left side margin (LABEL_AREA_WIDTH, or RIM_MARGIN with no habits to label, so an empty wheel fits a phone) on the right (rather than the much narrower
RIM_MARGIN) so CENTER_X lands exactly at SIZE_W/2 — a plain `mx-auto`
then centers the circle itself, not just the box. A negative-margin
trick to recenter an asymmetric box instead clipped the label/line
column off-screen on any viewport narrower than the box, since content
shifted past a scroll container's start edge isn't reachable by
scrolling. The added right-side space is blank canvas, never clipping
real content — RIM_MARGIN alone still easily covers the day-number labels.

### `const spokes = orderedHabits.flatMap((habit, ringIndex) => {`

Day ticks, one per cell edge of each ring. Built up front so every line's stagger delay is
its index, instead of a counter advanced while rendering.

### `const isInternalSeam = i > 0 && i < boundaryDays.length - 1;`

Skip the seam between two consecutive done cells — a run of
checked-off days reads as one unbroken block of color instead
of being cut into strips by the ordinary day-tick grid. The
ring's own outer start/end edges (i===0 or the last boundary)
always draw — those are the ring's real boundary, not a seam.

### `const spokeStart = ringCount + 1;`

Lines draw in order: ring boundaries, then day ticks, then label leaders.

### `const labelLineLength = Math.min(28, gridOuterRadius * 0.35);`

Short connector tick out of the ring, not a long run — scales with the
wheel's own radius instead of a flat pixel value so a small wheel
doesn't strand it disproportionately far from a tiny circle, capped
so it stays snug against every ring.

### `<svg className="mx-auto block" height={SIZE_H} viewBox={'0 0 ${SIZE_W} ${SIZE_H}'} widt...`

SIZE_W is built symmetric around CENTER_X (see above), so a plain
mx-auto centers the circle itself, not just an off-center box.

### `<g transform={'rotate(2 ${CENTER_X} ${CENTER_Y})'}>`

Whole wheel nudged 2° clockwise — a cosmetic rotation on top of
the calibrated geometry, not a change to the notch/day angles themselves.

### `const target = habit.cadence === "weekly" && habit.weekdays.length === 0 ? habit.target...`

Only an "any N times a week" habit (weekly, no fixed weekdays,
target above 1) tracks a count above 1 — every other cadence
and mode is a plain done/not-done check.

### `"stroke-transparent stroke-2 outline-none transition-colors duration-fast",`

outline-none + a shape-following stroke on focus-visible instead of
the default focus ring — box-shadow/outline both draw a rectangle
around an SVG path's bounding box, not around the wedge itself.

### `clickable && (done ? "hover:brightness-110" : "hover:fill-accent"),`

Hover reads as an affordance ("this is a data point") even
in read-only mode — only the click/keyboard handling below
is gated behind `clickable`. A "done" wedge already carries
its habit color, so hover brightens it instead of swapping
to the accent tint used for a "not done" cell.

### `startAngle - SEAM_OVERLAP,`

Widened by SEAM_OVERLAP on both sides so adjacent wedges
overlap by a hair instead of butting edge to edge —
anti-aliasing on an exact shared boundary otherwise lets
the page background bleed through as a dashed seam, most
visible when both wedges are the same "done" color and
should read as one unbroken arc. shapeRendering=crispEdges
was tried first but stair-steps unevenly along a curved
edge, which reads as the same dashed seam it's meant to fix.

### `cell.startDay === 1 && cell.startDay === cell.endDay,`

Only a single-day cell gets the flat-chord edge — a merged
multi-day cell (a week, or the whole month) spans far more
than the notch-adjacent sliver that edge treatment was
built for, and a straight chord across tens of degrees
cuts a visible triangle out of the wedge instead of a curve.

### `<g fill="none">`

Grid overlay — ring boundaries (habit rows), open arcs so the notch stays clear

### `<g>`

Grid overlay — cell boundaries (spokes), scoped to each ring's own band.
Drawing every day-tick the full HOLE_RADIUS-to-rim length made the weekly
and monthly rings visually look sliced into all 31 days too, even though
their wedges are merged — each ring now only gets ticks at its own cell
edges (week edges for a weekly ring, none but its outer edge for monthly).
Leader lines — one per ring, anchored exactly where that ring's arc meets the notch

### `const boundaryR = HOLE_RADIUS + ringIndex * ringThickness;`

Same radius as this ring's own boundary arc (the "ring-{i}"
path above) — anchoring at the ring's mid-band instead left a
visible gap, since no grid line is ever drawn there.

### `<line`

Runs the full length under the label too, not just the gap
before it — ruled paper doesn't stop where the word starts.

### `<foreignObject`

Text sits directly on the line, like handwriting on ruled paper —
not floating in a label box above it. Delete button only
shows on hover/focus so it doesn't clutter every line.

### `<div className="group relative flex h-full items-end justify-end gap-1">`

justify-end: a short name in a flex-1 span left its glyph
stranded far from the line/ring with a wide dead gap after
it — anchoring the whole row (dot+icon+name) to the box's
line-side edge instead keeps the word snug against the
line regardless of how short the name is.

### `<span className="translate-y-4 self-end">`

translate-y-4: same fix as the delete button below — the
touch-target's 44px hit box is taller than the text-xs
label line, so items-end alone centers the visible dot
well above the text instead of beside it.

### `className="touch-target absolute -bottom-4 right-0 opacity-0 transition-opacity duratio...`

-bottom-4: touch-target's 44px hit box is taller than the
text-xs/leading-none label line, so bottom-0 centered the
icon well above the text instead of beside it. Shifting the
box down by (44 - text line height) / 2-ish re-centers the
visible icon on the label's own baseline; the extra hit-area
below is empty space under the row, not clipped (see overflow:visible above).

## gym-performance-card.tsx

### `export function GymPerformanceCard({ habits, month, today, metadata }: GymPerformanceCa...`

Real data only — the most recent logged entry for the user's "gym"-type
habit (see habit-entry-form.tsx), never sample numbers.

## habit-board.tsx

### `const [wheelEditable] = useQueryState("edit", parseAsBoolean.withDefault(false));`

Wheel is a read-only progress display — no UI toggles this on anymore,
?edit=true still works as a manual override if ever needed.

### `const [counts, setCounts] = useState(`

Maps "habitId:period" -> check-in count for that period. 1 for a plain
daily/monthly/specific-weekday completion; up to a habit's target_count
for an "any N times a week" habit.

### `async function handleToggle(habitId: string, period: string, done: boolean) {`

done=true means the period already met its target — the next click
resets it to 0. done=false means one more check-in is owed — the next
click adds one, which the caller already confirmed stays under target.

### `setCounts((prev) => addCount(prev, key, -delta));`

Undo only this click: later clicks may already be on top of it.

### `async function handleSaveMetadata(habitId: string, period: string, data: Record<string,...`

Saving an entry also checks the habit off for that day server-side (see
UpsertCompletionMetadata) — mirrored locally so the grid cell updates too.

### `const allTags = Array.from(new Set(habits.flatMap((h) => h.tags))).sort((a, b) => a.loc...`

Chips are the union of every habit's own tags — no separate taxonomy to
manage, so a tag stops appearing as a filter the moment no habit has it
anymore. OR semantics: a habit shows if it carries any selected tag.

## habit-color-picker.tsx

### `export const HABIT_SWATCH_CLASS: Record<HabitColorValue, string> = {`

Static literal classes (not string-templated) so Tailwind sees every
class at build time — same pattern as focus-wall's CARD_CLASS.

### `export const HABIT_FILL_CLASS: Record<HabitColorValue, string> = {`

SVG wedge fill for the daily wheel — same static-literal-class
requirement as HABIT_SWATCH_CLASS above.

## habit-customize-dialog.tsx

### `export function HabitCustomizeDialog({ habit, open, onOpenChange, onSave }: HabitCustom...`

Icon + tags editor — the only place either attribute is changed, reached
from the grid row's Actions menu. Color keeps its own always-visible
picker (Wheel view); these two are edited less often so a dialog fits
better than another persistent on-row control.

## habit-entry-form.tsx

### `export function HabitEntryForm({ habit, period, initialMetadata, onClose, onSave }: Hab...`

Dynamic entry form rendered below the grid when a typed habit's row is
clicked — the mockup's "Dynamic fields based on habit type" panel. Field
list and validation both come from lib/habits/type-schemas.ts so a new
habit type only needs to be added there.

## habit-export-button.tsx

### `export function HabitExportButton() {`

Native browser "Save as PDF" print destination — same pattern as
CertificateActions, no PDF library needed. habit-print.css's
.habit-print-page rule breaks each chart in HabitPrintExport onto its
own page.

## habit-grid-row.tsx

### `function currentStreak(cells: WheelCell[], counts: Map<string, number>, habitId: string...`

Consecutive completed periods counting back from the most recent one that
has actually happened (see elapsedDays) — a habit's remaining, not-yet-lived
periods this month don't count as a break.

### `export function HabitGridRow({ habit, month, days, elapsed, counts, selected, onSelect,...`

One row of the habit grid — done/missed/future marks (check / x /
dot) are derived purely from the existing count+elapsed data, no new
stored state. A row whose habit has an entry form (see type-schemas.ts)
has a clickable name that opens it below the grid instead of just showing
the cadence icon.

### `const createdOn = habit.created_at.slice(0, 10)`

A period that ended before the habit existed is not a miss: QA #816 saw a new
habit start with a row of red crosses for the days before it was created.

## habit-grid.tsx

### `export function HabitGrid({ habits, month, today: todayDate, counts, metadata, onDelete...`

"1% Better" journal grid — table alternative to the daily habit wheel, same
data and cadence math (cellsForHabit via HabitGridRow), laid out as a
30-day table. Clicking a typed habit's name opens its entry form below the
table for today (see docs/plan: entries are today-only for now).

## habit-icon.tsx

### `export function HabitIcon({ icon, fallback: Fallback, className }: HabitIconProps) {`

Renders a habit's icon: a curated lucide component, a typed emoji (plain
text — no icon font/library covers arbitrary emoji), or the caller's
fallback (type or cadence icon) when icon is "" (no override).

## habit-print-export.tsx

### `const MIN_ROW_HEIGHT_PX = 36;`

Matches journal-theme.css's fallback print row height — the baseline
scaleGrid measures the table's natural size at before computing a target.
Floor scaleGrid won't shrink rows past for a many-habit table — matches
the on-screen h-9/min-h-9 size, below which a checkmark stops fitting.

### `export function HabitPrintExport({ habits, month, today, counts, metadata }: HabitPrint...`

Wheel and table render at their natural size (whatever the current habit
count / day count needs) — right before printing, each is measured and
uniformly scaled to fill its landscape page (both are vector, so any
factor stays sharp), instead of being stranded
small in one corner (few habits) or overflowing it (many). CSS alone
can't do this: a scale-to-fit needs the content's actual rendered size,
which only exists after layout. Uses `zoom`, not `transform: scale()` —
transform is paint-only and leaves the original (pre-scale) box for
pagination, so a shrunk-to-look-smaller table still split across two
printed pages and a shrunk wheel still clipped at the page edge. `zoom`
actually resizes the layout box, so the browser paginates and fits the
scaled* size.
Always mounted off-screen (not display:none) rather than only appearing
for print — Recharts' ResponsiveContainer measures its parent via
ResizeObserver at mount time, which doesn't reliably re-fire in the
instant between opening the print dialog and the browser's print
snapshot, so a display:none-until-print chart can render blank. Being
mounted with a real off-screen width means every chart already has real
pixels to report before Export is ever clicked; print CSS just moves it
into the page instead of triggering its first layout.

### `function scaleWheel() {`

The wheel is roughly as tall as it is wide, close enough to the
landscape page's own proportions that a uniform scale-to-fit,
centered in the box, fills it with no meaningful leftover space.

### `const { width: boxWidth, height: boxHeight } = box.getBoundingClientRect();`

Fit against fill-body's own box, not a hardcoded page size — it's
a flex sibling of the <h2> heading inside the fixed-height
section, so its real height already excludes whatever the
heading took, and its width already reflects the printer's
actual page size (Letter/A4) rather than a guessed constant.

### `function scaleGrid() {`

The grid table isn't wheel-shaped — it's a fixed ~30 day-column width
with a height that only depends on habit count, so it's rarely the
same proportions as the landscape box. `zoom` can only scale both
axes together, so whichever axis is further from the box's aspect
ratio drags the other one along and strands it (a short table left
small at the top, or a tall table's already-narrower width shrunk
even further). Adjusting row height first — grown for a short table,
shrunk for a tall one — brings the table's own proportions to the
box's before zoom ever runs, so zoom only has to make a small final
correction instead of carrying the whole width-vs-height gap.

### `const targetHeight = (boxHeight / boxWidth) * width;`

Solve for the row height that makes (header + rows * rowHeight),
once zoomed by width to fill the box, equal boxHeight exactly —
not a ratio of the *current* total height, which double-counts
the header (it doesn't grow with the rows) and misses the target
on a short table. Floored, not capped: filling the page is the
point, and an overshoot on a 1-habit table still isn't cropped —
the zoom step below shrinks it to fit either way. The floor only
exists so a long habit list doesn't shrink rows past legibility.

### `<section className="habit-print-page habit-print-landscape habit-print-fill">`

Wheel and table are the two wide layouts — each gets its own
landscape page (see the named @page rule in journal-theme.css)
and its content is scaled (see scaleToFit above) to fill it. The
three chart cards stay on the default portrait page, already
full-width there.

## habit-view-switch.tsx

### `export function HabitViewSwitch() {`

Same "view" query key/parser as HabitBoard's own useQueryState: nuqs keeps both
in sync through the URL, so this can sit beside the page-level buttons.

## journal-fonts.ts

### `export const journalSerif = Playfair_Display({`

Scoped to the habits grid view's journal theme only (see journal-theme.css)
— everywhere else keeps --font-sans/--font-mono from app/layout.tsx.

## reading-progress-card.tsx

### `export function ReadingProgressCard({ habits, month, today, metadata }: ReadingProgress...`

Real data only — the most recent logged entry plus this month's page total
for the user's "reading"-type habit, never sample numbers.

## sleep-quality-chart-inner.tsx

### `<YAxis`

Night-wake count on its own right-side axis — a separate scale
(0-5 wakes) from sleep duration, plotted as light bars behind the
hours line rather than crowding the same axis.

## sleep-quality-chart.tsx

### `export function SleepQualityCard({ habits, month, today, metadata }: SleepQualityCardPr...`

Real data only — driven by the user's "sleep"-type habit's stored
slept_at/woke_up entries (see habit-entry-form.tsx), never sample numbers.

## wedge-path.ts

### `function round(n: number): number {`

Polar-to-cartesian math for the daily habit wheel's SVG wedges. Plain
functions, no React — shared by DailyHabitWheel for both the clickable
wedge paths and the day-number labels around the rim.
Rounded to 2 decimals — full float precision here caused a server/client
hydration mismatch (SSR and the browser occasionally differ in the last
couple of significant digits of Math.cos/sin), which is invisible at SVG
scale but React still flags as an error. Rounding makes both renders emit
the identical string.

### `export function ringArcPath(`

A ring boundary drawn as an open arc (stroke only, no fill) spanning
[startAngle, endAngle] — used instead of a full <circle> because the wheel
has a pie-slice notch cut out on one side for habit-name labels, so ring
boundaries can't be closed circles.
The segment under day 1 (the width of `straightSpan`, starting at
startAngle) is drawn as a flat chord instead of following the circle —
that's the stretch a habit's leader line runs straight into, and the
arc's natural curve away from the line read as a kink right at the join.

### `straight = false,`

Day 1 of each ring borders the notch, where the habit's leader line
attaches — a curved outer/inner edge reads as detached from that
straight line, so day 1 gets flat chords instead while every other
day keeps the true arc.

## habit-print.css

Print layout for HabitPrintExport, split out of the old journal theme when habits moved into the app shell
(QA #816: own colours, no main nav, background stopping at ~530 px). The rules apply always, not only under
`@media print`, because the beforeprint handler measures this off-screen subtree to compute its zoom scale;
if the shape changed as print media engaged, the scale would be wrong. Actions and Completion columns
(last and third-last cells) are hidden in print. `--habit-print-row-height` is set by scaleGrid just before
printing; 52px is only the fallback.

ponytail: a dark-theme print now prints the dark palette (the journal theme forced a light paper palette).
Add a print-only light token override in globals.css if users print in dark mode.
