# frontend/components/paths

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## add-item-inline-row.tsx

### `const hasPlanError = Boolean(fieldErrors?.day_offset ?? fieldErrors?.cue_text ?? fieldE...`

a closed section hides its own errors, so it opens when one of its fields failed

## autosave-field.tsx

### `save: (text: string) => Promise<ActionResult<unknown>>;`

Must be a stable reference (useCallback): a new one restarts the saver.

### `export function AutosaveField({ id, label, placeholder, initial, failMessage, save, row...`

A free-text box that saves itself: typing is debounced into one request, blur sends it at once.

## buddy-detail.tsx

### `export function BuddyDetail({ progress }: { progress: BuddyProgressData }) {`

Everything about one buddy on this path: name, totals, today, next up, recent items, the last 14 days, and notes only when they chose to share.

## buddy-guest-invite.tsx

### `loginHref: string;`

Login URL that returns to the same join link.

### `export function BuddyGuestInvite({ invite, loginHref }: BuddyGuestInviteProps) {`

A join link opened while signed out: show who invited you and to what, then offer to log in.

## buddy-join-dialog.tsx

### `export function BuddyJoinDialog({ token, preview }: { token: string; preview: BuddyInvi...`

Opens from a shared join link: who invited you and to what, then join (sends the request) and go to the path.

## buddy-link-toggle.tsx

### `export function BuddyLinkToggle({ pathId, link }: { pathId: string; link: BuddyLink }) {`

The on/off switch for the reusable join link; while on, the link can be copied and shared.

## buddy-manage-dialog.tsx

### `function RequestRow({ pathId, buddy }: BuddyRowProps) {`

A join request: the link owner accepts or declines it; the requester can withdraw it.

### `export function BuddyManageDialog({ pathId, buddies, open, onOpenChange }: BuddyManageD...`

The list of everyone on this path: answer requests, share notes, remove a buddy. Opened from the buddy popover.

## buddy-marks-context.tsx

### `available: boolean;`

The user has accepted buddies to show.

### `progressOf: (buddyId: string) => BuddyProgress | undefined;`

One buddy's full progress, for the detail popover.

### `export function BuddyMarksProvider({ progress, saved, children }: { progress: BuddyProg...`

Whether to show buddies on the page (saved on the account) and what each buddy finished, read by item rows and the status strip.

## buddy-marks.tsx

### `export function BuddyMarks({ topicTag }: { topicTag: string }) {`

On an item row: an avatar (the buddy's initial) for each buddy who finished it (filled) or is up to it next (outlined). Click one for everything about that buddy. Nothing when buddies are hidden.

## buddy-panel.tsx

### `buddies: PathBuddy[];`

Live (pending or accepted) buddies; empty when none yet.

### `link: BuddyLink;`

The caller's join link.

### `export function BuddyPanel({ pathId, buddies, link }: BuddyPanelProps) {`

Header icon: opens a popover with the join-link switch and a Manage button for the people on this path.

### `<PopoverContent align="end" className="flex max-h-[80vh] w-80 flex-col gap-3 overflow-y...`

focus stays on the panel, not the first control, or the info tooltip would open by itself

### `<Button`

one layer at a time: the popover closes as the manage dialog opens

## buddy-person.tsx

### `export function Person({ name }: { name: string | null }) {`

Initial in a circle plus the full name, so each row says who it is at a glance.

## date-pick-button.tsx

### `value: string;`

`YYYY-MM-DD` the calendar opens on.

### `label: string;`

Names the button for screen readers (it is usually icon-only).

### `onPick: (date: string) => void;`

The date picked, as `YYYY-MM-DD`.

### `export function DatePickButton({ value, min, max, disabled, label, className, onPick, c...`

A button that opens the browser's calendar straight away and reports the picked date, with no field or
Save step in between. The date input is invisible and sits over the button, so the calendar opens right there.

## dismissible-notice.tsx

### `notice: string;`

The notice's name (backend PathNotices): what a signed-in user's account records as closed.

### `account: { dismissed: boolean } | null;`

Signed in: whether the account already closed it. null for a guest, whose choice stays in this browser.

### `guestStorageKey: string;`

localStorage key a guest's closed notice is kept under.

### `const closed = new Set<string>();`

keys closed this page view, so a browser that blocks storage still hides the notice

### `export function DismissibleNotice({ notice, account, guestStorageKey: guestKey, classNa...`

A notice the visitor closes once: on the account for a signed-in user (every device), in this browser for a
guest. A guest's notice is hidden on the server render so a closed one never flashes.

### `}`

storage blocked: closed for this page view only

## duration-field.tsx

### `initialDays?: number | null;`

Current duration in days (null/undefined = none).

### `onChange?: (days: number) => void;`

Called with the duration in days (0 = none) on every change.

### `name?: string;`

Also submits the days as a form field of this name (for forms read through FormData).

### `export function DurationField({ id, initialDays, disabled, onChange, name }: DurationFi...`

A number and a unit; the path stores days. Leave the number empty for an open-ended path.

## edit-group-dialog.tsx

### `groupPath: string[];`

[phase] or [phase, milestone].

### `export function EditGroupDialog({ pathId, groupPath, meta, onClose }: EditGroupDialogPr...`

Owner-only editor for a phase or milestone: name, description and span. Mount it only while open.

## edit-path-dialog.tsx

### `export function EditPathDialog({ path, onClose }: EditPathDialogProps) {`

Owner-only editor for a path's name, description and length. Mount it only while open.

## fork-path-button.tsx

### `export function ForkPathButton({ pathId }: { pathId: string }) {`

Copies a path someone else owns into the viewer's own paths and opens the copy.

## generating-notice.tsx

### `export function GeneratingNotice({ pathId, owner }: GeneratingNoticeProps) {`

Shown while a path generates: refreshes the page with backoff, and stops (with a manual way out) after POLL_TOTAL_MS.

### `useEffect(() => {`

The timer is the only way to re-read server data on a schedule; it is cleared on unmount, which is
also what happens when the status leaves 'generating' and the page stops rendering this notice.

## group-accordion.tsx

### `children: (items: PathItem[], group: ItemGroup) => ReactNode;`

Renders one group's items (list rows in the list view, a grid in the table view).

### `defaultOpen?: string[];`

Labels of the groups that start open; every group when omitted.

### `countAtEnd?: boolean;`

Put the done / total count at the right end of the header, before the chevron, instead of beside the title.

### `export const groupAnchorId = (index: number) => 'group-${index}';`

The id of a group's card, so a sidebar can scroll to it.

### `const { signal } = useGroupExpandSignal();`

Expand all / Collapse all live in the path toolbar now, not here.
Reacting to the shared signal by comparing against the last-handled id
during render (rather than in a useEffect) is React's documented
effect-free pattern for "adjusting state when an external value changes".

## group-count.tsx

### `items: PathItem[];`

The group's items; solved ones follow ticks as they are made.

### `export function GroupCount({ items, className }: GroupCountProps) {`

"solved / total" chip for a group, in the Categories list and on each group header.

## group-edit-bar.tsx

### `export function GroupEditBar({ pathId, phase, items, groupMeta }: GroupEditBarProps) {`

Owner's edit buttons at the top of a phase: one for the phase, one per milestone in it.

## group-expand-context.tsx

### `export function GroupExpandProvider({ children }: { children: ReactNode }) {`

Lets the "Expand all / Collapse all" controls live in the path toolbar
while the accordion state stays owned by PathItemGroups deep in a
sibling subtree — a context is the direct fix for two disjoint parts of
the tree needing to coordinate one shared action.

## guest-context.tsx

### `positions: ReadonlyMap<string, number>;`

1-based position of each item (by `topic_tag`) in path order.

### `export function useGuest(): GuestContextValue & { state: GuestState } {`

The signed-out visitor's progress on this path; only valid inside <GuestRoadmap>.

## guest-notices.tsx

### `export function GuestNotices() {`

What only browser-kept progress needs: today's plan, storage and shared-link prompts.

## index-view-toggle.tsx

### `saved: PathPreferences["index_view"];`

The layout saved on the account (null = never chosen): picking it again sends nothing.

### `const options: SegmentedOption<IndexView>[] = [`

always explicit: a bare URL means "however I last left it"

## insights-activity.tsx

### `activity: Map<string, number>;`

Problems solved plus revisions done, by local day (`YYYY-MM-DD`).

### `export function InsightActivity({ activity, today }: InsightActivityProps) {`

The last 26 weeks, one square per day, darker = more done that day. Weeks run left to right, Sunday at the top.

## insights-analytics.tsx

### `export function InsightAnalytics({ data, today }: { data: Insights; today: Date }) {`

The charts of `?view=analytics`: activity, solved over time, summary, revision health and difficulty. The progress percentage uses `percentOf`, like the header ring and the /paths cards (issue #794).

## insights-bars.tsx

### `fillClass?: string;`

Fill class for the filled part; the track is the muted one.

### `export function InsightBars({ rows, fillClass = "progress-fill-success" }: InsightBarsP...`

Done out of total per row: a thin bar from the baseline, the count at its end.

## insights-line.tsx

### `export function InsightLine({ series }: { series: Insights["series"] }) {`

Total solved, day by day: a 2px line over a faint area, the end value marked.

## insights-next-up.tsx

### `export function InsightNextUp({ toRevise, unsolved }: Pick<Insights, "toRevise" | "unsolved">) {`

What to do next: up to three due revisions, or the first unsolved problem when nothing is due.

## insights-panel.tsx

### `caption: string;`

One line that states what the chart shows, so the answer is readable without the chart.

## insights-queue-row.tsx

### `daysUntil: number | null;`

Null for a problem not solved yet; otherwise its revision is due (0) or overdue (negative). Decides what the buttons log: a revision done today, or solved.

## insights-queue.tsx

### `export function InsightQueue({ toRevise, unsolved }: Pick<Insights, "toRevise" | "unsolved">) {`

Continue = unsolved, Review = due, All = both. Solved problems with no revision due (or marked "No revision needed") are in none of them. The choice is a filter inside the view, so it is a query param (`?queue=`).

## insights-sidebar.tsx

### `export function InsightSidebar({ streak, schedule, week }: Pick<Insights, "streak" | "schedule" | "week">) {`

This path's own numbers. The streak is not the account-wide one shown on the profile.

## insights-revision.tsx

### `export function InsightRevision({ buckets }: { buckets: Insights["buckets"] }) {`

Where the solved problems stand in the revision schedule: one segmented bar, then the counts.

## join-path-button.tsx

### `title: string;`

List name, for the "add one more?" check.

### `refs: string[];`

The list's item refs: lets progress ticked as a guest be imported.

### `export function JoinPathButton({ pathId, slug, title, refs }: JoinPathButtonProps) {`

Subscribes to a list and, when this browser ticked items as a guest, imports them in the same step.

### `const guestRefs = useSyncExternalStore(`

How many items this browser ticked as a guest on this list (0 on the server render).

## module-meta.tsx

### `export function ModuleIcon({ item, className }: { item: PathItem; className?: string }) {`

The icon of a roadmap module's type.

### `export function resourceHref(mod: PathItem): string | null {`

Where a roadmap module's linked resource lives in the app; null when it has none.

## my-paths.tsx

### `const DISCOVER_PREVIEW = 4;`

Discover cards shown before "See more": two rows of the two-column grid.

### `layout?: string;`

`?layout=` override (URL → saved → default).

### `discover?: string;`

`?discover=1`: the whole Discover list instead of the preview.

### `export async function MyPaths({ layout, discover }: MyPathsProps) {`

The signed-in /paths index.

### `const indexView: IndexView = layout === "cards" || layout === "sheet" ? layout : (prefe...`

URL → saved on the account → default

### `const discoverPaths = [...publicLists, ...sharedPaths].filter((s) => !trackedIds.has(s....`

one "Discover" for everything not started yet: built-in lists and paths other learners shared

## new-path.tsx

### `const ownLists = userPaths.filter((s) => !isGenerated(s));`

Combine merges item lists, so a generated path (with its phases) is not offered.

### `await requireAnyPermission(ACCESS.PRACTICE);`

AI generation spends LLM quota: practice.use on top of content.paths

### `export function NewPath({ generate }: { generate: boolean }) {`

The create flow: build a path by hand or have AI generate one from a goal; each mode is its own route.

## notes-panel-context.tsx

### `export function NotesPanelProvider({ children }: { children: ReactNode }) {`

Lets "Edit notes" / "Hide notes" live in the path-settings menu in the
header while the panel itself is owned by PathSplitView deep in a
sibling subtree — same coordination problem GroupExpandContext solves.

## online-now.tsx

### `export function OnlineNow({ slug }: { slug: string }) {`

"N online" for a public path: a heartbeat every 60s while the tab is visible. Nothing until the first answer.

### `const watch = (node: HTMLElement | null) => {`

Started and stopped with the element (React 19 ref cleanup), like the other page-lifetime timers.

## path-actions-menu.tsx

### `generated: boolean;`

Built from a goal: only those can be regenerated.

### `export function PathActionsMenu({ path, generated }: PathActionsMenuProps) {`

The owner's path actions (regenerate, share, archive, delete) behind one three-dot button.

## path-controls.tsx

### `const UNTRACKED_STATUSES: readonly StatusChoice[] = ["all", "todo", "done"];`

Progress kept in the browser has no revisit or star.

### `groupOptions: GroupOption[];`

The groupings this path's data supports.

### `grouped?: boolean;`

Show the Group by chip; the notes and map views are flat, so they leave it out.

### `onGroupPick: (groupBy: GroupBy) => void;`

The user picked a grouping (to remember it on their account).

### `export function PathControls({ groupBy, groupOptions, status, tracked, solved, grouped ...`

Status and Group by chips; the choice lives in the URL, so a refresh or a shared link keeps it.

### `const hrefFor = (key: string, value: string) => {`

every choice is spelled out, so the chosen value always beats the saved one

## path-cta-link.tsx

### `export function PathCtaLink({ href, children }: PathCtaLinkProps) {`

Card call to action: a text link whose arrow slides when the card (or the link) is hovered.

## path-detail-body.tsx

### `intervals: number[];`

The caller's revision schedule for this path ([] when not tracked).

### `tracked: boolean;`

The path is on the caller's account: stars, revision, notes and saving work. Otherwise progress stays in the browser.

### `saved: PathPreferences | null;`

The layout and grouping saved on the account; null when there is none (signed out or not tracked).

### `medianProgress: number | null;`

Community median progress in percent, when the stats are public.

### `header: ReactNode;`

The path's title block; the actions and the progress sit at its right.

### `menu: ReactNode;`

The owner's path actions (a three-dot menu), top right.

### `notice: ReactNode;`

What to do about a path you do not track, shown under the header.

### `buddy: ReactNode;`

The study-buddy panel (owners and subscribers only); null for everyone else.

### `dailyLog: string;`

Today's study log text.

### `mistakes: PathMistake[];`

The mistakes logged on this path's problems.

### `export function PathDetailBody(props: PathDetailBodyProps) {`

Everything below a path's title, the same for every path, signed in or out.

### `function ProgressScope({ tracked, items, slug, children }: { tracked: boolean; items: P...`

Tracked: progress saves to the account. Otherwise it is kept in this browser, ticks laid over the items.

### `const [view, setView] = useQueryState("view", parseAsStringLiteral(PATH_VIEW_MODES).wit...`

URL -> saved on the account -> default

### `const planned = useMemo(() => items.some(hasDay), [items]);`

a path with planned days opens grouped by day unless the URL or the account says otherwise

### `const views: readonly PathViewMode[] = [...(generated ? GENERATED_VIEWS : LIST_VIEWS), ...`

the list view is behind a feature flag (off by default); editing items only exists there, so it opens it
Notes (only the problems that have one) needs an account to hold them

### `const shownView = (view === "insights" || view === "analytics") && tracked ? view : views....`

Insights (and its analytics section) is opened from the path settings menu, not the view switcher

### `const visible = useMemo(`

filter on what the click just did, but hand the rows the base items (they apply the queued changes themselves)

### `const groupBy = options.some((o) => o.value === groupParam) ? groupParam : planned ? DA...`

a saved or linked grouping this path's data no longer supports falls back to topic

### `const groups = useMemo(() => (groupBy === "none" ? [] : groupItems(visible, groupBy, pa...`

the Categories box sits left of the content (lg+) when the path is grouped; the map has no groups to jump to

### `const notesShown = notes.open && shownView === "list";`

the notes view needs the width: the Categories box steps aside while it is open

### `const flat = shownView === "map" || shownView === "notes" || inInsights;`

the map and the notes-only view are flat: no categories to jump to

### `const firstOpen = useRef<string | null>(null);`

Opening the path (no #row link) scrolls to the first problem not yet done, in the order shown.

### `if (!tracked || window.location.hash || !firstOpen.current) return;`

ponytail: tracked only (a guest's ticks load after mount); one scan per open, find() per item is O(n²) at path sizes

### `const clearFilter = (`

nuqs setters, not a Link: the date picker and status menu write through nuqs, which a plain navigation does not reset

### `const content =`

the insights view is about the whole path: the status filter and grouping don't apply to it

## path-detail.tsx

### `const PREVIEW_NOTICE = "preview";`

The preview notice's name on the account (backend paths.PathNotices).

### `intervals: number[];`

The caller's revision schedule ([] when they do not track it).

### `access: "owner" | "subscriber" | "viewer" | "guest";`

owner / subscriber: on their account. viewer: signed in, not tracking it. guest: signed out.

### `stats: PresenceStats | null;`

Community stats, for a path the caller does not track.

### `dismissedNotices: string[];`

Notices the signed-in caller closed on their account ([] for a guest).

### `origin: string;`

Site origin for the MCP URL and exported skill.

### `buddies?: PathBuddy[];`

The caller's live study buddies on this path (empty for none, or a guest).

### `dailyLog?: string;`

Today's study log text for a tracked path.

### `mistakes?: PathMistake[];`

The mistakes logged on this path's problems, shown under each question in the notes view.

### `export function PathDetail({ path, items, intervals, access, saved, stats, dismissedNot...`

/paths/<slug> for everyone: lists and roadmaps, signed in or out, share this page. Only the progress source and the actions differ.

### `const ai = !tracked ? <UseWithAi key="ai" generated={generated} name={path.name} origin...`

the "Use with your AI" button sits at the end of the title, for a path you do not track

### `const menu =`

the owner's path actions, top right of the page

### `const banner = !tracked ? (`

top of the page for someone who does not track the path: what to do about it, and who else is on it

### `const buddyPanel = tracked ? (`

owners and subscribers get the panel (viewers and guests never do)

## path-grid-table.tsx

### `hiddenColumns: string[];`

Column keys to leave out (already stated by the active grouping/filter).

### `reveal?: RevealRequest | null;`

A finder jump: scroll to the item's row if this table holds it.

### `label?: string;`

The table's accessible name. Grouped grids pass "<group> problems" so each table on the page has its own name.

### `interface PanelTarget {`

The revision cell that was clicked: which problem, and where the cell is on screen.

### `const live = useOptimisticItems(items);`

The problems with their queued (not yet saved) changes applied, so a click shows its result at once.

### `const lastOpenedId = useLastOpenedId(pathId);`

The element edits `rows` in place, so the array must stay stable across renders. It is also only replaced when
what the rows show changes: a save, or the refreshed page data after it, usually repeats what the click
already put on screen, and rebuilding the table for that is what made it flicker.

### `queue.enqueue(topicTag, checkClickOp((row as GridRow).check, tracked));`

the box cycles on its own, but what a click does depends on the problem: solve, un-solve, or log a due revision

### `const onRowClick = (e: CustomEvent<RowClickDetail>) => {`

A click on the rest of a row opens its note editor under it (not on the Problem link, which opens the problem).

### `const onLinkOpen = (e: Event) => {`

The Problem link lives inside the table's shadow DOM: remember which problem it opened, matched by its URL.

### `const leftFrom = getLastOpened(pathId);`

After a reload or back navigation, bring the row you left from into view (once per page load).

### `const targetItem = target ? live.find((i) => i.topic_tag === target.topicTag) : undefined;`

Read from the live items on every render, so the panel shows the result of each action as soon as the page refreshes.

### `const handledReveal = useRef(0);`

Scroll to a finder-jump row once per request (`items` changes identity on every render, so remember what was handled).

### `requestAnimationFrame(() =>`

two frames: the group may have just opened and the element renders its rows after that

### `return (`

text-sm is set here, not inherited: a grouped table sits in accordion content (text-sm) and an ungrouped one does not,
which made rows and text a different size between the two.

## path-grid-view.tsx

### `filters: string[];`

Active status filters (`done`, `revisit`, `starred`).

### `groupMeta?: Record<string, GroupMeta>;`

The path's `group_meta`, for the group icons.

### `const highlight = useCallback((itemId: string) => setLastOpened(pathId, itemId), [pathI...`

A finder link (`#path-row-<id>`): highlight the row like a last-opened one (until the next click) and scroll to it.

### `return (`

One grid per group: the page scrolls, each group collapses like in the list view.

### `return <PathGridTable hiddenColumns={hiddenColumns} items={items} reveal={reveal} />;`

Same natural height and page scroll as a group, so switching Group by never resizes the table.

## path-insights-view.tsx

### `export function PathInsightsView({ items, analytics }: PathInsightsViewProps) {`

The path's learning workspace: next up and the queue, beside streak, schedule and quick actions, then topic progress across the width. `analytics` swaps it for the charts.

## path-item-edit-dialog.tsx

### `onOptimistic: (patch: Partial<PathItem>) => void;`

Shows the edit on the row at once; React reverts it by itself if the save fails.

### `export function PathItemEditDialog({ pathId, item, onClose, onOptimistic }: PathItemEdi...`

Owner-only editor for every field of an item: title, type, difficulty, category, phase, milestone, link, details, day, cue and minutes. Mount it only while open.

## path-item-fields.tsx

### `export function ItemField({ id, label, error, className, ...input }: ItemFieldProps) {`

A labelled input with its error under it; the error is announced and tied to the input.

### `export function ItemSelect({ id, name, label, options, defaultValue, disabled }: ItemSe...`

A labelled select that submits with the form; "None" (no value) is always offered.

### `defaults?: Partial<Pick<ItemFormValues, "day_offset" | "cue_text" | "estimated_minutes">>;`

The item's current values (edit); `day_offset` is shown 1-based.

### `export function PlanFields({ idPrefix, disabled, errors, defaults }: PlanFieldsProps) {`

Day, cue and minutes: the optional planning fields of a path item.

## path-note-block.tsx

### `header?: ReactNode;`

The notes-only view: the problem's details as a header band above the note, in a card of their own.

### `<div className={cn("skeleton w-full rounded-md", isEmpty && !editable ? "h-4" : "h-16")...`

Matches the eventual real height for the common empty case so
lazy-mounting the editor doesn't reflow content out from under an
in-progress scroll — a skeleton taller than its real content shrinks
on mount and shifts every block below it.

## path-note-editor-inner.tsx

### `bare?: boolean;`

Sits in a card that already pads and tints it: no band of its own while editing.

### `onChange?: (content: JSONContent) => void;`

Called on every edit, before the debounced save, so a caller can show the latest text.

### `async function settle() {`

Leaving the note: save what is waiting, then re-read the page data once so the other views (notes-only,
insights) see the new text. Autosaves themselves never refresh the page.

### `const editor = useEditor({`

TipTap's useEditor keeps the editor's own editable state when options change, so the prop alone never
switches it: the panel-wide edit button flips `editable` and it is applied from the ref below (commit phase), on the same editor
instance (no remount, so unsaved typing survives). No update event: nothing changed in the note.

## path-note-editor.tsx

### `const PathNoteEditorInner = dynamic(`

TipTap is a heavy client-only dependency — dynamically imported per
frontend/CLAUDE.md's "Heavy Dependencies" rule (same treatment as Monaco).

## path-note-mistakes.tsx

### `export function PathNoteMistakes({ mistakes }: { mistakes: PathMistake[] }) {`

The mistakes saved for one question: what went wrong, and the correction beside it.

## path-note-question.tsx

### `export function PathNoteQuestion({ item }: { item: PathItem }) {`

What a note belongs to: the question (linked), its topic, difficulty, whether it is solved and where revision stands.

## path-notes-panel.tsx

### `renderHeader?: (item: PathItem) => ReactNode;`

The notes-only view: each note in its own card under this header (the split view already shows the problem beside the list).

### `function findScrollParent(el: HTMLElement): HTMLElement | null {`

The notes feed lives inside react-resizable-panels, which scrolls via its
own bounded box rather than the page — rootMargin percentages only make
sense measured against that box, not the full viewport, so the observers
below need it as an explicit `root`.

### `const activeTops = useRef(new Map<string, number>());`

top position (px from viewport top) of every block currently inside the
"active" band, keyed by item id — lets the observer pick the topmost
intersecting block deterministically instead of whichever one happened
to appear last in a single callback batch (which produced a stuck
highlight when several blocks crossed the band in one scroll tick).

### `const observeBlocks = useCallback(`

Two observers set up in a ref callback (React 19 cleanup) rather than
useEffect, same pattern as module-toc.tsx: their lifetime is exactly this
list's mount/unmount. Wrapped in useCallback so the ref identity only
changes when `items` does — without it, every scroll-driven state update
(activeItemId, mountedIds) redefines this function, and React tears down
+ rebuilds both observers (re-querying every item by id) on every single
highlight change, which is what was freezing the tab while scrolling.
- activeObserver: narrow band near the top of the viewport, drives which
left-list row is highlighted as the user scrolls (like module-toc).
- mountObserver: wide band around the viewport, lazily mounts the real
TipTap editor only for blocks near what's visible — a system path can
have 400+ problems, and mounting that many editors at once would hang
the tab. mountedIds only grows, so a scrolled-past block stays mounted
instead of flickering back to its skeleton.

## path-notes-view.tsx

### `export function PathNotesView({ items, mistakes, clearFilter }: { items: PathItem[]; mi...`

Only the problems that have a note or a saved mistake, each under its question and editable in place; the ones without a note are left out.

### `const [ids] = useState(() => new Set(items.filter((item) => noteText(item.notes) !== ""...`

The cards are the problems that had a note when the view opened, so clearing a note while editing it doesn't make its card vanish.

## path-row-card.tsx

### `solvedCount?: number;`

Items done: shows `done/total` and `% complete`; omit for a viewer with no progress (public, undiscovered).

### `children?: ReactNode;`

Call to action, bottom right (button); the card itself links to the path.

### `menu?: ReactNode;`

Overflow menu, top right.

### `export function PathRowCard({ path, solvedCount, children, menu }: PathRowCardProps) {`

The one path card, for members and anonymous visitors: cover tile left, stats + CTA right,
chips along the bottom. The title link is stretched over the whole card.

## path-sidebar.tsx

### `groups: ItemGroup[];`

The groups on screen, for the contents list.

### `title: string;`

What the groups are called ("Phase", "Day", ...).

### `export function PathSidebar({ groups, title }: PathSidebarProps) {`

The left box of a path page (lg+): the lesson table of contents, one entry per group with its count.

## path-split-view.tsx

### `const FOLLOW_DEBOUNCE_MS = 150;`

A fast scroll gesture crosses several short blocks in a row — each crossing
re-fires onActiveChange, and without debouncing, every one of those kicks
off its own smooth scrollIntoView on the left list, so several competing
animations interrupt each other mid-flight and the list visibly stutters.
Only the id the user's scroll settles on should actually trigger a follow.

### `const FOLLOW_SUPPRESS_MAX_MS = 3000;`

Clicking a left row kicks off its own smooth scrollIntoView on the right
panel — and every block that scroll passes through on the way to its
target crosses the notes feed's own "active" band, re-firing onActiveChange
for whatever happens to be mid-transit. Left unguarded, that chases the
left list right back off the row the user just clicked. Suppressing the
right→left follow until the animation actually *arrives* at the clicked
item breaks the loop — a fixed delay isn't enough, since a smooth-scroll to
a far-down (e.g. "middle of a 149-item path") item covers a lot more
distance, and takes correspondingly longer to settle, than one to a nearby
item; a delay sized for the fast case reads the mid-flight block as
"arrived" for the slow case and follows it instead.

### `const pendingTargetId = useRef<string | null>(null);`

Which item scrollToItem's own animation is still travelling toward — null
once it's confirmed arrived (or the safety-net timeout below gives up).

### `suppressFollowUntil.current = Date.now() + FOLLOW_SUPPRESS_MAX_MS;`

Safety net only — in case the target block never reports itself as
arrived (e.g. it's removed mid-scroll), so this doesn't suppress
following forever.

### `requestAnimationFrame(() => {`

The notes panel may have just been mounted by the state update above —
wait a frame so its DOM actually exists before looking up the block.
The left list also just remounted into the resizable-panel layout (a
different tree position than the plain, no-panel render), so it starts
back at scrollTop 0 — jump it (no animation, it's not visible yet as a
scroll) back to the row the user actually clicked.

### `const followActiveItem = useCallback((itemId: string) => {`

The reverse direction: the notes feed reports which block scrolled into
view, and the matching left-list row follows it — "nearest" is a no-op
when the row set the active id itself (via scrollToItem, already
visible), and brings it back on screen when the right panel scrolled it
out of the left panel's own (independently scrolling) view.

### `} else if (Date.now() < suppressFollowUntil.current) {`

arrived — safe to follow again

### `} else {`

still mid-flight past some other block — ignore it

### `}`

safety net expired, resume anyway

### `<div className="h-(--path-pane-h) overflow-y-auto">`

react-resizable-panels hardcodes overflow:auto + maxHeight:100% on each
panel — that only creates an actual (independently-scrolling) box when
an ancestor gives the group a real height, so this wrapper is required,
not decorative.

## path-summary.tsx

### `export function PathSummary({ summary }: PathSummaryProps) {`

One-line description; hovering it shows the full text at the pointer, only when the line is actually cut off.
`relative z-10` lifts it above the card's stretched title link so it can receive the hover.

### `function handlePointerEnter(event: PointerEvent) {`

Coordinates are relative to this line (positioned): the card lifts on hover with a transform, which would
make `fixed` coordinates relative to the card and put the tooltip in the wrong place.

## path-table-row.tsx

### `hideCategory?: boolean;`

The group header already names the category, so the row skips it.

### `const [item, applyEdit] = useOptimistic(synced, (current, patch: Partial<PathItem>) => ...`

an owner's edit shows at once; it falls back to the server's copy if the save fails

### `<div className="mt-1.5 flex min-h-3 items-center justify-between gap-2 leading-none">`

the revision text ends the category line, under the difficulty badge. min-h-3 keeps the line when the text
appears or goes (ticking a problem), so the row never changes height; leading-none keeps the gaps even.

## paths-sheet.tsx

### `export function PathsSheet({ paths }: PathsSheetProps) {`

One row per tracked path, spreadsheet style.

## paths-toolbar.tsx

### `export function PathsToolbar() {`

"Create path" covers hand-made and AI-generated paths: /paths/new has the Create manually | Generate with AI toggle.

## presence-strip.tsx

### `export function PresenceStrip({ stats, questions }: { stats: PresenceStats | null; ques...`

Four community numbers for a public path; nothing while too few people are learning it.

## progress-meter.tsx

### `medianProgress?: number | null;`

Community median in percent, shown as a comparison line.

### `export function ProgressMeter({ done, total, medianProgress = null }: ProgressMeterProp...`

The path's progress inline with the title: a small ring (the percentage is its aria-label) and the solved count. The percentage comes from `percentOf`, the same helper the /paths cards use, so the two never disagree by a rounding step (issue #794: 1% vs 2%).

## progress-sync-context.tsx

### `tracked: boolean;`

The progress is on the user's account: stars, revision and notes work. Otherwise it is kept in this browser.

### `export function usePathCaps(): PathCaps {`

What the visitor can do on this path page (see PathCaps).

### `export function ProgressSyncProvider({ children, send }: { children: ReactNode; send?: ...`

One save queue per path page: every status, star and revision change made on it is collected here and saved
as a single debounced request, while the page already shows the result (see useOptimisticItem).
`send` swaps the request (a course saves its module ticks through its own action); it must be a stable reference.

### `export function GuestProgressProvider({ items, children }: { items: PathItem[]; childre...`

The same queue for a path the visitor does not track (signed out, or just looking): changes land in this browser's
GuestStore instead of the account, so every row, table and map works unchanged. `children` gets the items with the
browser's ticks laid over them.

### `export function useProgressQueue(): SaveQueue {`

The path's save queue: `enqueue(topicTag, op)` queues a change and the page shows it at once.

### `function present(queue: SaveQueue, item: PathItem, intervals: number[]): PathItem {`

The page's data for a problem, with the server's last answer and the still-queued changes laid over it.

### `const base = answered`

only the progress fields: the answer does not carry the problem's title, category and the rest

### `export function useOptimisticItem(item: PathItem): PathItem {`

The problem as it will look once its queued changes are saved (and never a step behind its last save).

### `return present(queue, item, intervals);`

changes whenever any problem's queued or confirmed state does

### `export function useOptimisticItems(items: PathItem[]): PathItem[] {`

Many problems at once (the table): each one as `useOptimisticItem` would show it.

### `return items.map((item) => present(queue, item, intervals));`

changes whenever any problem's queued or confirmed state does

## public-paths-catalog.tsx

### `export function PublicPathsCatalog() {`

/paths for a signed-out visitor: the public paths, free to open.

## regenerate-path-button.tsx

### `export function RegeneratePathButton({ pathId, label }: { pathId: string; label: string...`

Retry for a generated path that has no progress to lose (failed or still generating), so no confirmation.

## remind-time-control.tsx

### `remindTime: string | null;`

The saved daily reminder time (HH:MM), null when off.

### `export function RemindTimeControl({ pathId, remindTime }: RemindTimeControlProps) {`

"Remind me at" a local time of day; "" means off. A pick shows at once and saves as one debounced request.

## reset-progress-dialog.tsx

### `export function ResetProgressDialog({ pathId, slug, items, open, onOpenChange }: ResetP...`

Warns what a sheet reset loses, downloads a backup of it, then clears this sheet's progress in one request. Other sheets keep theirs.

### `downloadExport(slug, items);`

the backup is taken from what is on screen, queued changes included, so it is never a step behind

### `await queue.flush();`

changes still waiting would be saved after the reset and bring ticks back

### `void reset();`

stay open until the request settles

## reveal-row-on-load.tsx

### `export function RevealRowOnLoad() {`

Scrolls to the row named in the URL hash (#path-row-<id>) when a flat, ungrouped list mounts. Renders nothing.

## revision-chip.tsx

### `export function RevisionChip({ item }: { item: PathItem }) {`

The list-view revision control: progress and next due date; opens the full revision panel.

## revision-panel.tsx

### `function todayInput(): string {`

Outside the component so the render stays pure (react-hooks/purity).

### `export function RevisionPanel({ item }: RevisionPanelProps) {`

The revision checkboxes of one problem and every action on them: check a step, pick dates, reset, no revision needed.

### `function apply(op: ProgressOp, message?: string, undoable = false) {`

Every change is queued and shown at once; the queue saves them together a moment later (and says if it can't).

### `toast.success(`

A mistaken "revised" check is one tap away from being undone.

### `function rangeFor(step: RevisionStep): { min?: string; max?: string } {`

A done revision stays between its neighbours (the solve before it, the next revision or today after it);
the next due date can move anywhere.

## revision-schedule-context.tsx

### `intervals: number[];`

Days per revision step for this path, e.g. [1, 3, 5, 7].

### `export function RevisionScheduleProvider({`

The path's revision schedule, provided once by the path page so list rows,
table cells and the revision panel all read the same schedule without it
being threaded through every component in between.

## revision-schedule-form.tsx

### `export function RevisionScheduleForm({ pathId, intervals, onDone }: RevisionScheduleFor...`

Edits the path's revision schedule: a horizontal timeline with one numbered step per revision (the day it lands on, then its days), plus presets and Add a step.

### `<ol className="flex overflow-x-auto">`

one frame: every step is a cell with its number and landing day on top and its days stepper below

## revision-settings.tsx

### `items: PathItem[];`

The sheet's problems as shown now (queued changes included): what Export and the reset backup contain.

### `<RevisionScheduleForm intervals={intervals} pathId={pathId} onDone={() => setOpen(false...`

mounted only while open, so every opening starts from the saved schedule

### `if (file) void importProgress(file);`

picking the same file again must still fire

## revision-step-list.tsx

### `const dayNumbers = cumulativeDays(state.steps.map((s) => s.days));`

Each step shows its gap (`+3d`); the tooltip gives the planned day counted from solving (day 4). The dates above are the real ones, which move when a revision is late.

### `rangeFor: (step: RevisionStep) => { min?: string; max?: string };`

The days a revision's date may take: a done one between its neighbours, the next due date anywhere.

### `onMarkDone: () => void;`

The next milestone was clicked: that revision was done today.

### `onUndo: () => void;`

The latest done milestone was clicked: take that revision back.

### `onPickDate: (step: RevisionStep, date: string) => void;`

A date was picked for a done step (its revision date) or the next step (its due date), as `YYYY-MM-DD`.

### `function alertFor(state: RevisionState): { text: string; tone: "due" | "overdue" } | nu...`

The one alert of the panel: the next revision is due today or late.

### `export function RevisionStepList({ state, disabled, rangeFor, onMarkDone, onUndo, onPic...`

The scheduled revisions of a problem as one timeline of numbered milestones; dates are what you read and edit.

### `const act = !disabled && (step.state === "next" || (step.state === "done" && step.no ==...`

the next milestone marks itself done; the latest done one takes itself back; the rest are plain

### `step.state === "next" ? "hover:bg-primary/15" : "hover:border-destructive hover:bg-back...`

hover previews the result: the next box fills softly with a check; a done box hollows out with an undo arrow

## solved-filter.tsx

### `export function SolvedFilter({ range }: { range: SolvedRange | null }) {`

"Solved on" chip: one day or a from-to range, kept in the URL (`?solved=`) so a refresh or shared link keeps it.

### `const edit = (next: Partial<SolvedRange>) => {`

one date picked fills the other, so the range is never half-open

## start-date-control.tsx

### `startedOn: string | null;`

The saved "Day 1" (YYYY-MM-DD), null until chosen.

### `remindTime: string | null;`

The saved daily reminder time (HH:MM), null when off.

### `export function StartDateControl({ pathId, startedOn, remindTime }: StartDateControlPro...`

"Day 1 starts" for a path the viewer follows: a pick shows at once and saves as one debounced request.

## start-path-button.tsx

### `title: string;`

Path name, for the "add one more?" check.

### `slug?: string;`

The source path's slug and item refs in path order: lets progress ticked as a guest be imported.

### `const guestCount = useSyncExternalStore(`

How many items this browser ticked as a guest on the source path (0 on the server render).

## today-row.tsx

### `rowId: string;`

Unique on the page (checkbox and note ids).

### `context?: string;`

Where the row belongs, e.g. the path's name in a cross-path list.

### `line: string | null;`

The item note as one line; null when it is richer than one plain paragraph (so the box never overwrites it).

### `export function TodayRow({ rowId, topicTag, title, context, cue, minutes, skill, carrie...`

One planned item: tick it, and once ticked, write the one line that makes it stick.

## today-strip.tsx

### `currentDay: number;`

The server's current day (1-based); it waits on an unfinished day.

### `paused: boolean;`

The path is waiting on currentDay (server `paused_since` is set).

### `initialLog: string;`

Today's saved log text.

### `items: PathItem[];`

The items as the page shows them right now (queued ticks applied).

### `authoring: boolean;`

The owner is editing the plan: warn about days that are too full.

### `export function TodayStrip({ pathId, currentDay, paused, initialLog, items, authoring }...`

Today's slice of a planned path: what to do, a tick and a recall line each, a log, and a gentle catch-up.

### `const due = items`

the server owns which day is current: its items are due today, earlier open ones are carried over

## track-or-combine-panel.tsx

### `const addsNew = pathIds.length === 0 || pathIds.some((id) => !trackedIds.has(id));`

Combining only paths already tracked adds nothing new to work on.

## use-import-progress.ts

### `export function useImportProgress(pathId: string, items: PathItem[]): (file: File) => P...`

Returns a handler that restores a progress backup file onto this sheet (adds to current progress, never clears).

### `await queue.flush();`

changes still waiting would be saved after the import and could overwrite it

## use-row-notes.ts

### `export function useRowNotes() {`

Which problems have their note editor open under the row, and the notes typed this visit (page data lags the save).

## use-with-ai.tsx

### `origin: string;`

Site origin, e.g. https://mindforge.example.

### `export function UseWithAi({ name, slug, generated, origin }: UseWithAiProps) {`

Popover button: the sign-in-free MCP URL to paste into an AI assistant, and a downloadable SKILL.md.

## waving-buddy.tsx

### `export function WavingBuddy({ className }: { className?: string }) {`

A friendly study buddy in a hoodie who blinks and waves. Colours are illustration tokens; motion stops for reduced-motion users.

### `<path d="M26 160C26 124 50 108 80 108s54 16 54 52z" fill={HOODIE} />`

hoodie

### `<rect fill={SHADE} height="22" rx="8" width="20" x="70" y="92" />`

neck and ears

### `<ellipse cx="80" cy="74" fill={SKIN} rx="34" ry="38" />`

face

### `<path d="M45 74C39 44 58 28 82 28c26 0 42 18 34 46-5-12-12-20-26-24-14 8-30 10-45 24z" ...`

hair

### `<path d="M60 62q8-6 16-1M84 61q8-5 16 1" fill="none" stroke={HAIR} strokeLinecap="round...`

brows, eyes

### `<circle cx="56" cy="87" fill="var(--buddy-blush)" opacity="0.4" r="6" />`

cheeks, nose, smile

### `<g className="wave-arm">`

waving arm
