# frontend/app/(app)/learning/subjects

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function editSectionsAction(concept: string, batch: z.input<typeof batchSc...`

Applies a debounced batch of edits, deletes and a new order in one request (one transaction on the server).

### `export async function addSectionAction(concept: string, section: z.input<typeof section...`

Adds one block to the concept's page.

### `export async function saveNotebookPrefsAction(prefs: z.input<typeof prefsSchema>): Prom...`

Saves the learner's view and grouping on the account.

### `export async function setEventStatusAction(input: z.input<typeof statusSchema>): Promis...`

Sets the outcome of one calendar event. scope=single with the occurrence start makes a recurring series
detach that one occurrence (a series itself rejects an outcome); a plain event ignores both. Returns the
id the event has now, since a detached occurrence is a new row.

## layout.tsx

### `export default async function SubjectsLayout({ children }: { children: React.ReactNode ...`

Sidebar of every concept beside the page; stacks on a phone.

## page.tsx

### `export default async function NotebookPage({ searchParams }`

The Notebook home: the interview/event timeline, then every knowledge point with a status filter and per-point edits (I know this, Start over, Hide, Rename), then the daily review cap. It replaced the separate Knowledge tab; the sidebar already lists subjects and concepts, so the subject and cluster cards were dropped. /learning/knowledge redirects here (next.config).
