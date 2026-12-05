# frontend/components/journal

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## journal-entry-card.tsx

### `selectable?: boolean;`

Merge-select mode (see useJournalMerge) — only meaningful for
source: "entry" entries. When selectable, clicking the card toggles
selection instead of expanding it.

### `const EASE_SMOOTH = [0.22, 1, 0.36, 1] as const;`

Matches globals.css --duration-normal / --ease-smooth.

### `if (isTask) {`

Read-only: a completed What Now? task projected onto its finished day,
not a real journal row — nothing to expand, edit, delete, or merge.

### `<div`

Controlled (not <details>) so expanding one card can grow it to the
row's full width and animate — the other cards in the flex-wrap row
reflow around it, native <details> can't drive that. Click only
opens (or, in merge-select mode, toggles selection); closing is the
dedicated button below, not another click on the (now full of
markdown links/text) card body.

## journal-entry-form.tsx

### `function todayLocalISODate(): string {`

Local (not UTC) so the default doesn't roll over a day early/late near
midnight — matches the "2006-01-02" format the backend's entry_date expects.

### `draft?: Partial<Pick<FormValues, "category" | "subcategory" | "title" | "content">>;`

Prefill for a new entry that didn't come from an existing saved row —
e.g. an AI-structured suggestion from a pasted note. Ignored when entry
is set (editing always wins).

### `onSaved?: () => void;`

Called instead of navigating to the journal list on save — lets a
dialog-hosted usage (paste-to-structure) close itself in place.

### `contentAutoFocus?: boolean;`

Focuses the content textarea on mount — used when this form opens from
the quick-capture input so writing continues without an extra click.

### `function onContentBlur() {`

Only for a brand-new entry with no category/subcategory/title typed yet
— never overwrites something the user (or an edit) already set. Content
itself is left exactly as written; only the "other fields" get
AI-suggested, in place, no separate box or panel.

## journal-markdown.tsx

### `const components: Components = {`

Bare h1–h6/p/blockquote/pre/code/table are styled at full lesson-page
scale in app/globals.css's @layer base (frontend/CLAUDE.md: "never
re-style them per component"). A sticky-note-sized journal card can't use
those elements as-is, so every node gets its own small renderer here
instead of fighting the base styles with descendant-selector overrides.

### `table: ({ children }) => (`

Intentionally overflow-x-auto, not .table-responsive: journal markdown tables
are often narrow (2-3 cols) and .table-responsive forces a 600px minimum
width, which would make them scroll needlessly on mobile. This scrolls
only when a table actually overflows.

## journal-paste-capture.tsx

### `export function JournalPasteCapture({ categories }: JournalPasteCaptureProps) {`

Paste anywhere on the journal page outside a real input/textarea and AI
suggests a category/subcategory/title, plus a cleaned-up rewrite of the
text itself (structure, grammar, conciseness — same facts, no invented
ones). Opens as the same bottom-right floating panel "Ask your AI"/ticket
chat use (LessonFloatingPanel), not a modal — nothing saves until the
user reviews the prefilled form (still fully editable) and hits Save.

### `useEffect(() => {`

Global paste listener — there's no non-effect equivalent for a
document-level browser event (same reasoning as LabQuickOpen's global
Ctrl+P listener).

## journal-timeline.tsx

### `const EASE_SMOOTH = [0.22, 1, 0.36, 1] as const;`

Matches globals.css --duration-slow / --ease-smooth so the mount cascade
reads as the same motion language as the rest of the app. Two-level
stagger (group, then its cards) via variant propagation — only the top
<ol> declares initial/animate, everything below inherits.

### `function groupByDate(entries: JournalEntry[]): DateGroup[] {`

entries arrive newest-day-first from the API, so entries sharing a date
are already adjacent — one sequential pass groups them without a Map.

## journal-toolbar.tsx

### `const TYPING_PAUSE_MS = 800;`

Quick-capture input. Typing doesn't
open the full form right away — it waits until the user pauses.
Position/width stay fixed across both states; height is conditional (FLOATING_BOX_OPEN_CLASS)
so the closed single-line input isn't stranded inside a tall empty box, and
the open form still gets a bounded height for its flex-1 textarea to fill.
Not LessonFloatingPanel here: that component intentionally auto-sizes to
content, which is exactly what a fixed, equal-size box can't do.

### `function useDraggableBox(boxRef: RefObject<HTMLDivElement | null>) {`

Lets the user drag the box off its default corner anchor. Offset is a
translate3d layered on top of the fixed position, clamped to the viewport
at drag-start so it can never be dropped off-screen with no way back.

### `function useResizableBox(boxRef: RefObject<HTMLDivElement | null>) {`

Bottom-right corner handle, sized in raw px once the user grabs it — same
clamp-at-drag-start approach as useDraggableBox so it can't grow past the
viewport edge from its current position.

### `const delta = Math.max(e.clientX - r.startX, e.clientY - r.startY);`

Locked 1:1 — one delta drives both axes so width and height always
move together, instead of dragging into an arbitrary rectangle.

### `function useMinimizable() {`

Hide the box behind a small chat-launcher-style bubble; hovering the
bubble previews the closed input via CSS (group-hover), clicking it pins
the box back open — the hover preview alone wouldn't work on touch.

## journal-topics-nav.tsx

### `export function JournalTopicsNav({ entries, currentTitle }: { entries: JournalEntry[]; ...`

The topic tree in both shells: a sticky rail on desktop (shell of
components/courses/course-sidebar-rail.tsx, fixed w-72) and a right-anchored
drawer on mobile (components/courses/course-sidebar-drawer.tsx).

## journal-topics-tree.tsx

### `onNavigate?: () => void;`

Closes the mobile drawer after an entry is selected.

### `export function JournalTopicsTree({ entries, onNavigate }: JournalTopicsTreeProps) {`

The Journal's course-page-style tree: category = section, entry = module.
Mirrors components/courses/course-sidebar.tsx's shape (collapsible
sections, search, row-per-item) — no completion/progress here, since a
journal entry has no "done" state to track.

## journal-topics-view.tsx

### `export function JournalTopicsView({ entries }: { entries: JournalEntry[] }) {`

The Journal's course-page-style layout: a topic tree (rail on desktop,
drawer on mobile) next to a reading pane for whichever entry is selected.
Selection lives in the URL (?entry=) so it's shareable/refresh-safe, same
as every other filter/sort/page state in this app.

## use-journal-merge.ts

### `export function useJournalMerge(entries: JournalEntry[]) {`

Drives JournalTimeline's "merge two cards for a day" flow: pick a day,
select exactly two of its real (source: "entry") entries, confirm —
their content combines destructively into one entry and the other is
deleted (backend transaction, see MergeEntries). A single-slot Ctrl+Z
undoes only the most recent merge — not a general undo/redo stack.

### `useEffect(() => {`

Global keydown — there's no non-effect equivalent for a document-level
browser shortcut (same reasoning as the paste listener in
journal-paste-capture.tsx).

## use-journal-structure.ts

### `export const MIN_STRUCTURE_LENGTH = 20;`

Ignores accidental short input (a word, a link) — only a real note-sized
chunk of text is worth an AI call. Shared by JournalPasteCapture (paste)
and JournalQuickAdd (typed then blurred).

### `export function useJournalStructure() {`

Shared "call AI structure -> open floating panel -> prefill the entry
form" flow: nothing saves until the user reviews the still-fully-editable
prefilled JournalEntryForm and hits Save.

## journal-entry-form.tsx

### `const [duplicate, setDuplicate] = useState<DuplicateHit | null>(null);`

Set when saving would repeat an entry the student already has; they choose update or save as new.

### `async function updateDuplicate(target: DuplicateHit) {`

Rewrites the existing entry with this text; the server keeps its previous text as a version.

## journal-entry-history.tsx

### `export function JournalEntryHistory({ entryId, versions }: { entryId: string; versions: JournalEntryVersion[] }) {`

Earlier texts of an entry, newest first. Restoring keeps the current text as a version too.

### `window.location.reload();`

The form holds the old values; reload so it shows the restored text.
