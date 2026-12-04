# frontend/lib/library

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function listLibraryItemsAction(filter: LibraryListFilter): Promise<Action...`

Read through a server action (not apiGet in a server component) because
the picker dialog searches interactively — same pattern
lib/workspace/items-actions.ts's searchWorkItemsAction uses.

### `export interface CoursePickerOption { id: string; title: string; slug: string }`

── "Add to course…" course/section pickers for the standalone /library page ──
Fetched via server actions (not lib/courses/* — a cross-feature import the
boundaries lint would flag) straight against the same backend endpoints
the courses feature itself calls.

## server.ts

### `export async function getLibraryItems(): Promise<LibraryItemPage> {`

Server Component read for app/(app)/library/page.tsx's initial render —
interactive re-search from there on goes through listLibraryItemsAction
(lib/library/actions.ts), same split as every other list+search page here.

## types.ts

### `export type LibraryKind = "lab" | "quiz" | "notes";`

Types mirroring backend/internal/library — see docs/courses.md "Course
library ('Add from library')".
