# frontend/lib/learning

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## notebook.ts

### `export const NOTEBOOK_VIEWS = ["edit", "read"] as const;`

knowledge.ViewEdit / ViewRead and GroupSubject / GroupStatus.

### `export const NOTEBOOK_DEFAULTS: NotebookPrefs = { view: "edit", group: "subject" };`

knowledge.DefaultPrefs

### `export const SECTION_KINDS = [`

knowledge.SectionKinds, with the label each block shows.

### `export const MAX_TITLE = 120;`

knowledge.MaxSectionTitleRunes / MaxSectionBodyRunes

### `export const MAX_SECTION_OPS = 100;`

knowledge.MaxSectionOps

### `export interface SectionChanges {`

What the learner changed so far, by section id; the page shows it over the server's sections.

### `order: string[] | null;`

Ids in the wanted order; null while the order is untouched.

### `export function applyChanges(sections: SectionView[], c: SectionChanges): SectionView[] {`

The sections as the learner sees them: server rows with the pending changes applied.

### `return [...live].sort((a, b) => (rank.get(a.id) ?? order.length) - (rank.get(b.id) ?? o...`

Sections the order does not know (added meanwhile) keep their place after the known ones.

### `export type QueueItem =`

One queued change; the saver keeps the last one per key (`f:<id>:<field>`, `d:<id>`, `o`).

### `export function toBatch(queue: Queue): SectionsBatch {`

The one request for a set of queued changes: the same shape as the backend's SectionsEdit.

### `export function dropFailed(c: SectionChanges, failed: QueueItem[]): SectionChanges {`

The changes minus the ones a rejected request carried: the shown page reverts for those and keeps the rest.

### `export function bump(epochs: Record<string, number>, failed: QueueItem[]): Record<strin...`

Bumps the remount counter of every block whose field edit failed.

### `export function move(ids: string[], id: string, by: -1 | 1): string[] {`

Moves one section a step up or down in the shown order.

### `const STATUS_ORDER = ["gap", "stuck", "learning", "taught", "fixed", "new", "mastered",...`

Status groups in the order the sidebar lists them: what needs work first.

### `export function groupConcepts(concepts: ConceptSummary[], group: NotebookGroup, query: ...`

The sidebar tree: concepts matching `query`, grouped by subject (A-Z) or by status (needs work first).

### `export const hasDate = (iso: string | null | undefined): iso is string => !!iso && !iso...`

The backend sends a missing date as null or Go's zero time ("0001-01-01..."); neither is a due date.

## timeline.ts

### `export const EVENT_STATUSES = ["scheduled", "done", "passed", "rejected", "offer"] as c...`

calendar.EventStatus*: every status an event can show (cancelled events are not in the feed).

### `export const STATUS_BADGE: Record<EventStatus, string> = {`

Semantic badge class per status (tokens only).

### `export const KIND_LABEL: Record<string, string> = {`

calendar.Kind*: the label each kind shows.

### `export function statusChoices(kind: string | undefined): readonly EventStatus[] {`

The statuses a learner may set by hand, per kind. An event with no kind is a synthesized read-only entry
(assessment, group, course), so it has none. Cancelling is never set by status (the backend rejects it).

## use-notebook-prefs.ts

### `function newSaver(initial: NotebookPrefs) {`

What the account holds is tracked here: the endpoint takes both fields, so a send fills in the one that did not change.

### `export function useNotebookPrefs(saved: NotebookPrefs) {`

View and grouping: the URL wins, then what the account saved, then the default (already folded into `saved`).
A change shows at once in the URL and goes to the account in one debounced request.

### `}`

each field is a primitive, so the saver skips one the account already holds

## notebook.ts

### `export function routeParam`

Next 16 hands dynamic params over still URL-encoded when they hold an encoded slash ("AI%20%2F%20LLM"), so subject and concept names like "AI / LLM" matched nothing and the page 404ed. Decode once; a value that is not valid percent-encoding is returned as is.
