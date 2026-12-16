# frontend/app/(app)/learning/(hub)/subjects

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

The Notebook home, which replaced the separate Questions and Knowledge pages: timeline, search, state/starred/importance filters and every point as a collapsible row. A row opens to its saved answer and takeaways; `?view=answers` opens them all. Rows without a question link to their concept's notes. The concept sidebar comes from the layout, which shows it only when knowledge memory is on.

## actions.ts

### `export async function editKnowledgePointsAction`

Applies a debounced batch of point edits (I know this, Start over, Hide, Rename) in one request, one transaction on the server.
