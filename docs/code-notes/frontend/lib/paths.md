# frontend/lib/paths

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `const result = await apiAction<LearningPath>("POST", "/api/paths", { ...input, force_ne...`

The person typed this name on purpose; the near-duplicate guard (force_new) is for the AI connector.

### `export async function startPathAction(pathId: string, startedOn: string): Promise<Actio...`

Sets the caller's "Day 1" for a path; every item's due date follows from it.

### `export async function moveOnAction(pathId: string): Promise<ActionResult> {`

Leaves the paused day behind and starts the next one today; the open items stay as carried over.

### `export async function remindPathAction(pathId: string, remindTime: string | null): Prom...`

Sets (HH:MM, the caller's local time) or clears (null) the caller's daily reminder for a path.

### `export async function bulkProgressAction(`

Saves a batch of progress changes (status, star, revisions...) for many problems in one request and one
transaction; the path page's debounced save queue is its only caller.

### `export async function importPathProgressAction(`

Restores a whole sheet's progress backup: every change lands in one transaction, or none does.

### `export async function resetPathProgressAction(pathId: string): Promise<ActionResult<{ k...`

Puts the sheet's own problems back to untouched (status, revisions, stars) in one request; problems that are also on
another sheet keep their progress and are counted in kept_shared.

### `export async function updateProgressNotesAction(`

No revalidatePath: this autosaves every couple seconds while the user
types, and revalidating re-runs the whole path page (items, preferences, daily log, buddies, mistakes) on
every save and remounts every note editor (same reasoning as lib/wiki/actions.ts). The editor refreshes the
page data once, when the user leaves the note (path-note-editor-inner.tsx).

### `export async function savePathPreferencesAction(`

Saves the view (list/table) and/or grouping the user just picked on the path page, on their account, so the
next path they open (on any browser) starts that way. Fire-and-forget from the toggles; the page the click
navigates to already carries the choice in its URL, so nothing needs revalidating.

### `export async function generatePathAction(`

Generated paths: generation is an async job, so these return the shell/updated path and the
detail page polls until its status leaves "generating".

### `export async function forkPathAction(pathId: string): Promise<ActionResult<LearningPath...`

Copies a viewable path (path + items) into a new one owned by the caller.

### `const IMPORT_CHUNK = 100;`

Items per bulk request (the backend caps one request at 100 problems).

### `export async function importGuestProgressAction(`

Marks as done, on the caller's own copy of a path, the items a guest ticked in the browser. `positions` are
1-based places in path order (a fork keeps the source's order); `guestId` lets the server drop the guest's
anonymous community-stats row. Each chunk of 100 is one all-or-nothing request.

### `export async function importGuestListProgressAction(`

Marks as done, on a system list the caller has just subscribed to, the items a guest ticked in the browser.
Progress is keyed by `topic_tag`, so the refs apply as they are; any not in the list are dropped.

### `export async function setBuddyLinkAction(pathId: string, enabled: boolean): Promise<Act...`

Study buddy: a reusable join link the owner switches on or off. Writes go through here so the panel refreshes afterwards.

### `export async function previewBuddyLinkAction(token: string): Promise<ActionResult<Buddy...`

What a join link points at, for the confirm dialog; fails for an unknown, switched-off or own link.

### `export async function peekBuddyLinkAction(token: string): Promise<ActionResult<Pick<Bud...`

Who invited whom to what, for a visitor who is not signed in yet; nothing else about the path is exposed.

### `export async function joinBuddyLinkAction(token: string): Promise<ActionResult<PathBudd...`

Sends a join request for a link token (from ?buddyToken=); the link owner accepts or declines it.

### `export async function saveDailyLogAction(pathId: string, date: string, text: string): P...`

The day's free-text log; autosaved like notes, so no revalidatePath (it would remount the editors).

## check-state.ts

### `export type CheckState = "todo" | "done" | "due";`

What a problem's checkbox shows: unsolved, solved, or solved with a revision waiting.

### `export function checkState(item: PathItem, intervals: number[], now: Date | null): Chec...`

`due` once the next revision's day has come (or the problem was marked to revisit) and a revision can still be logged.

### `export function checkClickOp(state: CheckState, tracked: boolean): ProgressOp {`

What a click on the checkbox does: solve, un-solve (history is kept), or — when a revision is due — log it as
done today, so the checkbox goes back to solved without opening the revision panel. Progress kept in the
browser has no revisions, so it only toggles.

## duration.ts

### `const MAX_DURATION_DAYS = 1095;`

Longest duration the backend accepts (paths_duration_days_check).

### `export function toDays(value: string | number, unit: DurationUnit): number {`

`value` of `unit` in days, whole days; 0 when it is not a positive number.

### `export function splitDays(days: number | null | undefined): { value: string; unit: Dura...`

A duration in the largest unit that divides it evenly, for filling the field back in.

### `export function formatDuration(days: number): string {`

"12 weeks", "90 days", "3 months"; the unit a person would say.

## format-count.ts

### `export function formatCount(n: number): string {`

Under 100 the exact number; above it a compact form (1.2k).

## generated.ts

### `export function isGenerated(path: Pick<LearningPath, "goal_description">): boolean {`

A path built from a goal (by the AI or from a template) carries its goal; a hand-made one does not.

## generation-poll.ts

### `export const POLL_TOTAL_MS = 10 * 60_000;`

Give up polling a generating roadmap after this long (WCAG 2.2.1: no endless auto-refresh).

### `export function pollDelay(attempt: number): number {`

Wait before refresh number `attempt` (0-based): 3s, 6s, 12s, 24s, then 30s.

## grid.ts

### `{ key: "status", label: "Status", type: "tristate", options: [CHECK_LABEL.todo, CHECK_L...`

Checkbox order = the three looks: unchecked, checked, mixed (revision due). A click's effect comes from the problem's state, not from the cycle (see PathGridTable).

### `{ key: "revision", label: "Revision", readonly: true, clickable: true, toneKey: "revisi...`

Clicking a revision cell opens the revision panel (see PathGridTable).

### `export function redundantColumns(groupBy: GroupBy, filters: readonly string[]): string[] {`

Columns that a grouping or a single status filter already states for every visible row:
grouping by topic/difficulty/metadata key (e.g. day) makes that column constant per group, and one `done` / `revisit`
/ `starred` filter makes Status / Star constant. Showing them again is noise.

### `export function gridColumns(items: PathItem[], hidden: readonly string[] = [], tracked ...`

The grid's columns for these rows: no `hidden` ones, and no Day / Topic / Difficulty column when no problem has a value for it.

### `const untracked = tracked ? [] : ["starred", "revision"];`

progress kept in the browser has no stars, revision schedule or "revisit" status

### `export const noteSlot = (topicTag: string) => 'note-${topicTag}';`

Slot name of the note editor shown under a problem's row.

### `export interface GridRow extends Row {`

`topicTag` is not a column — it keys the progress update fired by a cell edit.

### `check: CheckState;`

The checkbox's state before a click (the table cycles its own copy of `status`).

### `export function toGridRows(`

`today` dates the revision cells. `lastOpenedId` is the problem the visitor left from: its row gets a background so it is easy to spot on return.
`buddyAvatars` lists the study buddies to draw at the right edge of a problem's title cell (by topic tag): filled = finished it. Empty when none or when buddies are hidden.

### `openNotes: ReadonlySet<string> = new Set(),`

Topic tags whose note editor is open under the row.

### `const revision = today ? revisionState(item, intervals, today) : null;`

`today` is null until the browser knows the visitor's day; the revision cell stays empty until then.

## group-items.ts

### `export type GroupBy = string;`

"none", "topic", "difficulty", or `meta:<key>` to group by a path-item metadata key (e.g. `meta:day`).

### `icon?: string | null;`

Icon name from the path's `group_meta` (topic groups only).

### `eyebrow?: string;`

A heading drawn above this group, for the first of a run that shares one (a course's section groups).

### `export const DAY_GROUP = "day";`

Groups by the item's planned day (`day_offset`), earliest first.

### `function groupByDay(items: PathItem[]): ItemGroup[] {`

Planned-day groups ("Day 1" = offset 0), earliest first, unplanned items last.

### `export function groupOptions(items: PathItem[], topicLabel: string): GroupOption[] {`

The groupings a path's data supports: the built-ins plus one per metadata key its items carry, so new data needs no code.

### `function groupByMeta(items: PathItem[], key: string, meta: Record<string, GroupMeta>): ...`

Metadata groups in value order (numbers numerically, else first-seen), items without the key last.

### `export function groupItems(items: PathItem[], groupBy: GroupBy, meta: Record<string, Gr...`

Buckets items by topic or difficulty; difficulty groups follow easy → hard, topics keep first-seen order.

### `export function phaseGroups(items: PathItem[]): PathItem[] {`

A path's items, in order, with the phase (first group_path entry) as the topic, so one grouping (and one table
column) serves generated and hand-made items alike. An item without a phase keeps its own category.

## guest-progress.ts

### `const DAY = 86_400_000;`

A signed-out visitor's progress on a public path: kept in this browser only, as a set of item refs
(`topic_tag`s), under `mf:guest:v1:<kind>:<ref>`. Community counts are anonymous: the server only learns a
signed random id and, when it changes, the visitor's progress percent on the path.

### `persisted: boolean;`

False when the browser blocks storage: ticks work for this visit but will not be remembered.

### `pendingLink: { refs: string[]; link: ProgressLink } | null;`

A valid link from the address bar, waiting for the visitor to confirm or dismiss it.

### `today: { from: number; to: number } | null;`

Today's planned items (1-based, inclusive), when the visitor has a plan.

### `export function percentOf(done: number, total: number): number {`

Progress as a whole percent, rounded down so only a finished path is 100; the backend derives the bucket from it.

### `}`

storage blocked: nothing to remove

### `function otherStored(kind: string, ref: string): { key: string; stored: Stored }[] {`

Every other path of this kind that has stored progress in this browser (its key and stored state).

### `}`

storage blocked: nothing shared

### `export function readGuestId(): string | null {`

The anonymous id this browser was issued, if any (also sent when its progress is imported into an account).

### `export function readGuestDone(kind: string, ref: string, refs: string[]): string[] {`

Refs this browser has marked done on a path, limited to refs that still belong to it.

### `export function clearGuest(kind: string, ref: string): void {`

Forget this browser's progress on a path and the anonymous id, after it was imported into an account.

### `async function postPresence<T extends { id?: string }>(url: string, payload: Record<str...`

POST to a public presence endpoint with this browser's anonymous id; the issued id is kept. Null when it failed.

### `remove(ID_KEY);`

the stored id is not one this server signed (key rotated, or tampered with): drop it and get a fresh one

### `export async function pingOnline(kind: string, ref: string): Promise<number | null> {`

One heartbeat on a public path: how many people are viewing it now, or null when it can't be told.

### `export class GuestStore {`

One public path's guest progress, as an external store for `useSyncExternalStore`. It loads from this
browser on first subscribe (the server render sees an empty state), saves on every change, and reports to
the community stats at most once per page load plus once, debounced, after the progress percent changes;
`refs` are the path's items in order.

### `this.state = { ...s, today: s.start && s.perDay ? todayRange(s.start, s.perDay, this.re...`

computed here, not in render: the clock is impure

### `done: new Set(`

a problem ticked on any other sheet in this browser counts here too, like the account's shared progress

### `setDone(ref: string, done: boolean): void {`

Marks one item done or not done; a no-op when it already is.

### `private forgetElsewhere(ref: string): void {`

Unticking must stick: drop the ref from the other sheets' saved progress, or it would come back on reload.

### `applyLink(): void {`

Apply the waiting link: a union with what is already done, plus its plan. Never removes anything.

### `dismissLink(changes: Partial<GuestState> = {}): void {`

Close the link prompt (and drop the fragment from the address bar), optionally with changes to keep.

## icons.tsx

### `const PATH_ICONS: Record<string, LucideIcon> = {`

The icon names a path or group may carry; mirrors `pathIcons` in backend/internal/paths/icons.go.

### `export function PathIcon({ name, generated, className }: IconProps & { name: string | n...`

A path's icon, or the default for its type when none is set (or the name is not one we draw).

### `export function GroupIcon({ name, className }: IconProps & { name: string | null | unde...`

A group's icon; draws nothing when it has none.

## insights.ts

### `revisions: number;`

Revisions logged across all problems.

### `buckets: Record<RevisionBucket, number>;`

Solved problems by where their revision stands.

### `byTopic: Tally[];`

Largest topics first.

### `activity: Map<string, number>;`

Problems solved plus revisions done, by local day (`YYYY-MM-DD`).

### `unsolved: PathItem[];`

Problems not solved yet, in path order.

### `streak: number;`

Days in a row with a solve or revision on this path. A day still in progress does not break it: with nothing done today it counts up to yesterday.

### `schedule: { date: string; count: number }[];`

Revisions planned for each of the next seven days, tomorrow first. What is due now is in `toRevise`.

### `week: { solved: number; revised: number; previous: number };`

The last seven days including today; `previous` is solves plus revisions in the seven days before.

### `toRevise: RevisionDue[];`

Problems whose revision can be logged now, most overdue first.

### `series: { date: string; total: number }[];`

Total solved at the end of each day, from the first solve (at most `SERIES_DAYS` back) to today.

### `export interface RevisionDue {`

A solved problem whose revision can be logged now; `daysUntil` is negative once overdue.

### `export function buildInsights(items: PathItem[], intervals: number[], now: Date): Insig...`

Every number and series the insights view draws, computed from the path's problems (as the page shows them) and its revision schedule.

### `for (const [d, n] of solveDays) if (d < toDateInput(day)) total += n;`

problems solved before the window start the line already counted

## last-opened-scope.ts

### `export const LAST_OPENED_SCOPE = { PATHS: "paths", COURSES: "courses", ASSESSMENTS: "as...`

Scopes for lists that are not a path: the id remembered is the card the visitor opened.

## last-opened.ts

### `const listeners = new Set<() => void>();`

The problem a visitor last opened on another site, per sheet, so coming back shows where they left off.
sessionStorage is per browser tab: two tabs on different sheets (or the same one) each remember their own.

### `}`

storage blocked: nothing remembered

### `function clearLastOpened(pathId: string, itemId: string): void {`

Forget the remembered item, but only if it is still `itemId` (something else may have been opened since).

### `export function claimScroll(pathId: string): boolean {`

True once per page load for a sheet: the first render of its last-opened row should scroll it into view.

### `export function useLastOpenedId(pathId: string): string | null {`

The id last opened in this sheet / course (null on the server and when nothing is remembered).

### `export function useClearLastOpenedOnClick(pathId: string): void {`

Whatever row is highlighted as last opened (a link click, a finder jump, a return visit) loses it on the next click anywhere.

### `export function scrollIfLastOpened(el: HTMLElement | null, pathId: string, isLastOpened...`

Ref callback for a row: if it is the last-opened one, scroll it into view once per page load.

### `export const LAST_OPENED_ROW = "ring-1 ring-inset ring-primary/40 bg-primary/5";`

Classes that make the last-opened row stand out.

### `export function useRememberOpened(scope: string, id: string) {`

For a card in a list: spread `props` on its root element; `isLast` says to highlight it. Clicking a link inside remembers the card.

## learning.ts

### `function daysBetween(from: string, to: string): number {`

Whole days from `from` to `to` (YYYY-MM-DD, local calendar).

### `export function overloadedDays(`

Planned days (1-based) whose minutes add up to more than `limit`.

### `export function activeDays(items: Pick<PathItem, "solved_at">[], today: Date, window: n...`

How many of the last `window` days (today included) had an item done. Never a resetting streak.

### `export function plainNote(notes: JSONContent | null | undefined): string | null {`

The note as one line of text, or null when it holds more than a single plain paragraph (so a one-line box
never overwrites a richer note written in the notes panel).

## note-text.ts

### `export function noteText(node: JSONContent | undefined): string {`

A note's plain text, blocks joined by spaces; "" for a note with nothing typed in it (an empty paragraph counts as none).

## plan.ts

### `interface PlanValues {`

The planning fields of a path item as the forms hold them. `day` is 1-based (the API's day_offset + 1).

### `description?: string;`

Only present when the form has a details field (the edit dialog).

### `export function safeHref(url: string | null | undefined): string | undefined {`

The link when it is http(s), else undefined: stored links are untrusted, so never put another scheme in an href.

### `export function readItemForm(fd: FormData): { values: ItemFormValues; errors: FieldErro...`

Reads and checks the item form (title, link, details, day, cue, minutes); the server stays authoritative.

### `export function toIsoDate(date: Date): string {`

A local calendar date as YYYY-MM-DD (what the API and `<input type="date">` use).

### `export function parseIsoDate(iso: string): Date {`

Parses YYYY-MM-DD as a local date (not UTC, which would shift the day west of Greenwich).

### `export function applyItemPatch<T extends { day_offset?: number | null; due_on?: string ...`

The item as it will look after an edit. due_on follows the new day_offset: the start date is recovered from
the current due_on - day_offset, so with no current due date there is nothing to count from and it is null
until the server's copy arrives.

### `export function dueLabel(dueOn: string, today: Date, locale?: string): string {`

The due-date label of a not-yet-done item. A missed date is stated plainly ("Was due ..."), never as a failure.

## preferences-saver.ts

### `export const pathPreferencesSaver = new DebouncedSaver<PathPreferences>(`

Saves the path view and grouping the user picks. One saver for the whole tab, because they belong to the user,
not to a path: flipping the view back and forth, or changing the view and the grouping together, becomes a
single request after a short pause, and picking what is already saved sends nothing.

## progress-export.ts

### `export function buildExport(slug: string, items: PathItem[], now = new Date()): ExportF...`

The sheet's progress as a JSON backup, keyed by `topic_tag` so it restores onto any sheet sharing those problems.

### `export function parseExport(text: string, sheetTags: ReadonlySet<string>): { updates: P...`

Turns a backup file into bulk changes for this sheet. Problems not on the sheet and problems with nothing to
restore (todo, no star, no revisions) are skipped, so an import adds to current progress and never clears it.
Returns an error message when the text is not a backup this app wrote.

### `ops.push({ type: "review_reset" }, ...reviews.map((reviewed_at): ProgressOp => ({ type:...`

the status change may already have recorded a revision; replace the history with the backed-up one

### `export function downloadExport(slug: string, items: PathItem[]): void {`

Saves the backup as a file download in the browser.

## progress-link.test.ts

### `const ok = parseProgressFragment("#p=0,2-3,9&s=2026-11-01&n=2&c=5", refs.length);`

positions past the path (and 0) are dropped; ranges expand

### `expect(parseProgressFragment("#p=1-999999", 5)).toEqual({ ok: true, link: { positions: ...`

made for a different version of the path

### `const merged = mergeDone(new Set(["a", "e"]), ["b", "e"]);`

applying a link only ever adds

## progress-link.ts

### `export const MAX_FRAGMENT_BYTES = 8 * 1024;`

The progress link a guest's AI assistant can hand back: `#p=1-14,20&s=2026-11-01&n=5&c=120`.
p  finished items as 1-based positions in path order, ranges allowed (a position list stays far under the
size cap, unlike item ids); s  plan start date; n  items per day; c  the path's item count, so a link
made for an older version of the path is refused instead of ticking the wrong items.
The fragment never reaches a server, so nothing is stored or logged.

### `positions: number[];`

Valid 1-based positions only; unknown ones are already dropped.

### `for (let p = Math.max(from, 1); p <= Math.min(to, total); p++) out.push(p);`

clamp before looping so "1-999999" cannot stall the page

### `export function parseProgressFragment(hash: string, total: number): ParsedLink {`

Validates a location hash against a path of `total` items. Nothing here applies anything.

### `export function mergeDone(existing: Iterable<string>, incoming: Iterable<string>): Set<...`

Merging a link never removes anything the guest already finished.

### `export function refsAt(positions: number[], refs: string[]): string[] {`

Refs at the given 1-based positions; positions outside the path are dropped.

### `export function todayRange(start: string, perDay: number, total: number, now: Date): { ...`

The items planned for today as a 1-based inclusive range, or null before the start or after the end.

## progress-ops.ts

### `export type ProgressOp =`

One change to a problem's progress, as sent to `POST /api/progress/bulk`. Mirrors
backend/internal/paths (ProgressOp): keep both in sync.

### `export interface ProgressUpdate {`

The ordered changes queued for one problem.

### `const LAST_WINS: ReadonlySet<ProgressOp["type"]> = new Set(["starred", "no_revision", "...`

Setting a value twice in a row is the same as setting it once, so the earlier of two adjacent ones is dropped.
Everything else is kept exactly as clicked: status and revision changes depend on the state before them (a
done -> revisit pair is not the same as revisit alone), so the server replays them in order.

### `export function appendOp(ops: readonly ProgressOp[], op: ProgressOp): ProgressOp[] {`

`ops` with `op` appended, replacing the previous op instead when both set the same value.

### `function addDays(anchor: string, days: number): string {`

`anchor` plus `days` calendar days (UTC, like the backend).

### `function nextDue(item: PathItem, intervals: number[]): string | null {`

When the next revision is due: the latest milestone plus the step after the revisions done; null once all are done.

### `function recomputeDue(item: PathItem, intervals: number[]): PathItem {`

Re-dates the next revision of a solved problem; a no-op for any other (the backend's recomputeDue).

### `function applyOp(item: PathItem, op: ProgressOp, intervals: number[], now: string): Pat...`

One op applied the way the backend will apply it; ops the backend would reject leave the item unchanged.

### `if (op.status === "todo") return { ...item, status: "todo", revision_at: null };`

an un-check keeps the solve date, the revisions and "no revision needed"; only the next due date goes

### `if (op.status === "revisit") return { ...item, status: "revisit", revision_at: now, sol...`

ticking on this sheet confirms it here, whether or not it was solved elsewhere first

### `const fresh = !item.solved_at;`

a problem never solved starts a fresh schedule; one solved before resumes it

### `export function applyOps(item: PathItem, ops: readonly ProgressOp[], intervals: number[...`

The problem as it will look once the queued `ops` are saved: what the page shows while the (debounced) save is
still on its way. The server's answer replaces it.

## revision.test.ts

### `const iso = (offset: number, hour = 9) => new Date(2026, 2, 10 + offset, hour).toISOStr...`

10 Mar 2026, local

### `expect(s.steps.slice(1).map((x) => dayDiff(x.date, NOW))).toEqual([3, 8, 15]);`

each projected step is its length after the previous milestone: due day 0, then +3, +5, +7

## revision.ts

### `export interface RevisionSource {`

The fields of a path item that describe its revision progress.

### `reviews?: string[];`

Date of each revision done, oldest first.

### `no_revision?: boolean;`

Marked "no revision needed".

### `no: number;`

1-based revision number.

### `days: number;`

Days this step waits after the previous milestone.

### `date: Date;`

When it was done (done), is due (next) or is projected to be due (upcoming).

### `daysUntil: number | null;`

Calendar days until the next revision; negative when overdue.

### `label: string;`

Short text for a table cell or chip, e.g. `1/4 · in 3d`.

### `export function dayDiff(to: Date, from: Date): number {`

Whole calendar days from `from` to `to` (local time).

### `function relativeDue(daysUntil: number): string {`

`due today`, `2d overdue` or `in 3d` for a number of calendar days until a revision.

### `export function revisionState(item: RevisionSource, intervals: number[], now: Date = ne...`

Where an item stands in the path's revision schedule. The server owns the
next due date (`revision_at`); the steps after it are projected from it.

### `export function cumulativeDays(intervals: number[]): number[] {`

The cumulative day each step lands on if every revision is done on time, for previewing a schedule.

### `export function formatRevisionDate(d: Date): string {`

`Mar 3`: how a revision date is shown everywhere.

### `export function toDateInput(d: Date): string {`

The `YYYY-MM-DD` value of an `<input type="date">` for a local date.

### `export function fromDateInput(value: string): string {`

A picked `YYYY-MM-DD` as the ISO timestamp sent to the API (local noon, so the calendar day survives UTC).

## roadmap-graph-layout.ts

### `function connectorPath(fromX: number, fromY: number, toX: number, toY: number): string {`

Curved dashed connector from the right edge of `from` to the left edge of
`to` — mirrors the hand-drawn bezier links roadmap.sh's SVGs use between a
trunk topic and its branches.

### `export function buildRoadmapLayout(phases: RoadmapPhase[]): RoadmapLayout {`

Auto-layouts one radiating "trunk" per phase: a phase box on the left with
milestone clusters stacked and vertically centered on it, each cluster a
bordered group containing its modules in a 2-column grid — plain SVG
shapes + dashed bezier connectors, the same technique roadmap.sh's own
(hand-authored) SVGs use, just computed instead of hand-positioned.

## roadmap-tree.ts

### `key: string;`

group_path joined with "/" (the key of LearningPath.group_meta).

### `title: string;`

Empty when the items sit directly under the phase.

### `export function buildRoadmapTree(items: PathItem[], groupMeta: Record<string, GroupMeta...`

Turns a roadmap's flat items (group_path = [phase, milestone]) into phase -> milestone -> module, in the order
items first appear by order_index. Items with no path land in one trailing "Other" phase.

### `export function nextModule(phases: RoadmapPhase[]): { milestone: RoadmapMilestone; item...`

The first module not yet done, with the milestone it belongs to.

## row-id.ts

### `export function pathRowId(itemId: string): string {`

DOM id of a path item's row: the anchor the finder links to (`/paths/<slug>#<id>`) and the split view scrolls to.

### `export function itemIdFromRowId(rowId: string): string {`

The item id inside a row id from `pathRowId`.

### `export function scrollToRow(rowId: string): boolean {`

Scrolls a row to the middle of the screen and highlights it for a few seconds, so the eye finds it. False when the row is not on the page.

### `const on = { backgroundColor: "hsl(var(--primary) / 0.14)", boxShadow: "inset 0 0 0 2px...`

Ring and tint hold for most of the time, then fade, so the row is easy to find after the scroll settles.

### `export function onRevealRow(handler: (rowId: string) => boolean): () => void {`

Subscribe to reveal requests; return true from `handler` to say you took care of the scroll.

### `export function revealRow(rowId: string): boolean {`

Brings a row into view: a view that hides it (a collapsed group) opens it first via `onRevealRow`; otherwise a plain scroll. False when this view has no such row.

## save-queue.test.ts

### `}`

always inside the 500ms quiet time

### `expect(sent[0]).toHaveLength(1);`

4s of clicking: the 3s cap fired

### `await vi.advanceTimersByTimeAsync(100); // sent, not yet confirmed`

a stable reference while nothing changes

### `expect(queue.opsFor("a")).toEqual([done]);`

sent, not yet confirmed

### `expect(queue.opsFor("a")).toEqual([done, star(true)]);`

clicked while the first batch is on its way

### `await vi.advanceTimersByTimeAsync(600);`

the follow-up batch

### `expect(queue.confirmedFor("a")?.status).toBe("done"); // ...but the view does not step ...`

nothing queued any more...

### `await vi.advanceTimersByTimeAsync(3999);`

...but the view does not step back to the old values

### `expect(queue.confirmedFor("a")?.status).toBe("revisit");`

the first answer's timer is due now

## save-queue.ts

### `export type SendBatch = (updates: ProgressUpdate[]) => Promise<{ ok: boolean; error?: s...`

Sends one batch of updates; resolves with whether the server saved them all.

### `delayMs?: number;`

Quiet time after the last change before the batch is sent.

### `maxWaitMs?: number;`

The longest the first change waits, however busy the user keeps the queue.

### `onError?: (message: string) => void;`

A batch was rejected: its changes (and anything queued after) are dropped.

### `confirmedMs?: number;`

How long the server's answer to a save stays on screen while the refreshed page data is on its way.

### `export class SaveQueue {`

Collects a user's progress changes and saves them together: one request per burst instead of one per click.
Changes wait `delayMs` of quiet (at most `maxWaitMs`), then go out as a single batch, oldest first.

It is also a store for `useSyncExternalStore`: `opsFor(topic)` is what is still on its way for a problem
(sent but not yet confirmed, then queued), so the page can show the result before the save lands, and
`confirmedFor(topic)` is the server's answer to the last save, kept on screen for a moment so the view never
steps back to the old values in the gap before the refreshed page data arrives (that gap was the flicker).
The global listeners (hide the tab, close it) only exist while something is subscribed.

### `subscribe = (listener: () => void): (() => void) => {`

`useSyncExternalStore` subscribe: also arms the tab-hide and unload handlers while anyone is listening.

### `}`

leaving the page: send whatever is still waiting

### `getVersion = (): number => this.version;`

Changes whenever any queued or in-flight change does.

### `opsFor = (topicTag: string): readonly ProgressOp[] => {`

What is still on its way for one problem; the same array until that problem's changes change.

### `confirmedFor = (topicTag: string): PathItem | undefined => this.confirmed.get(topicTag);`

The server's answer to the latest save of a problem, for a few seconds after it; undefined otherwise.

### `forget(): void {`

Drops the server's recent answers, so fresh page data (after a sheet reset) shows at once.

### `flush(): Promise<void> {`

Sends everything queued now; resolves when it and any batch already on its way are settled.

### `this.pending = new Map();`

Later changes were made on top of the rejected ones, so they go too; the page shows the saved state again.

### `private confirm(items: PathItem[]): void {`

Keep the server's answer on screen until the refreshed page data has had time to arrive, then let it go.

### `if (this.confirmed.get(tag) === answered.get(tag)) dropped = this.confirmed.delete(tag)...`

a newer save has replaced it: that one's own timer will clear it

### `private onHide = () => {`

A hidden tab may never get another chance to save; closing with changes unsaved asks first.

## skill-template.ts

### `interface SkillInput {`

The SKILL.md a visitor can export from a public path page. It is built in the browser from this one
template (no endpoint, no tokens, nothing secret). Every tool the text calls is written as name(...) and
must exist in backend/internal/mcpconnect (`tools` for /mcp, `publicTools` for /mcp/public): the Go test
TestSkillTemplateToolsExist reads this file and checks it. Keep tool mentions in that form only.

### `generated: boolean;`

A hand-made path is tracked by subscribing; a generated one by starting (copying) it.

### `pageUrl: string;`

The page of the path, e.g. https://host/paths/<slug>; it shows the guest view when signed out.

### `publicMcpUrl: string;`

The sign-in-free MCP endpoint, e.g. https://host/mcp/public.

### `mcpUrl: string;`

The authenticated MCP endpoint, e.g. https://host/mcp.

## solved-filter.ts

### `export interface SolvedRange {`

Inclusive local-day range; `from === to` is a single day.

### `export function parseSolvedRange(raw: string | null): SolvedRange | null {`

URL form: `2026-11-05` (one day) or `2026-11-01..2026-11-09`. Anything else means no filter.

### `export function solvedInRange(item: Pick<PathItem, "status" | "solved_at">, range: Solv...`

Solved on a day inside the range, judged in the viewer's time zone (ISO dates compare as strings).

### `export function lastDays(days: number, now = new Date()): SolvedRange {`

Quick picks counted back from `today`, a local `YYYY-MM-DD`.

## use-path-builder.ts

### `export function usePathBuilder(allPaths: LearningPath[], itemsByPathId: Record<string, ...`

Selection state for the /paths/new builder: which existing paths are
checked, which of their (deduped) problems got unchecked, and any
hand-typed problems the user added on top. Kept in one hook so the panel
component stays within the 2-useState convention.

## use-today.ts

### `let cached: { key: string; date: Date } | null = null;`

One Date per calendar day, so the snapshot is stable between renders.

### `export function useToday(): Date | null {`

The visitor's current day, or null on the server and during hydration. Anything shown as "due in 2d" depends on
the visitor's timezone, which the server does not know, so it renders after hydration instead of mismatching.
