# frontend/app/(app)/journal

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function mergeJournalEntriesAction(`

Destructive: otherId's content is appended onto keepId and otherId is
deleted, atomically (backend transaction). The caller holds the response's
`removed` entry (plus keepId's pre-merge content) to offer Ctrl+Z undo via
undoJournalMergeAction.

### `export async function undoJournalMergeAction(`

Reverses one merge: restores keepId's content to what it was before the
merge, then recreates the removed entry (a new row/id — only its fields
need to come back, not its original identity). Single-level undo, scoped
to the most recent merge only.

### `export async function structureJournalEntryAction(text: string): Promise<ActionResult<S...`

Suggestion only — never writes to the database. The caller reviews the
suggested category/subcategory/title and creates the entry itself via
createJournalEntryAction, using the pasted text as content verbatim.
