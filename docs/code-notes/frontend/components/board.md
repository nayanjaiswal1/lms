# frontend/components/board

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## board-app.tsx

### `export function BoardApp({ initialTasks, initialTemplates, initialProjects, initialDiar...`

Root of the Linked Task Board: flat list by default, a matrix tab
switched in-page (local state, not a route), quick-capture, and template
controls. Minimal chrome per requirement 7.

## board-list.tsx

### `export function BoardList({ tasks, diaryEntries, projects }: BoardListProps) {`

Flat list, default view — no grouping or sort controls (requirement 7).

## board-matrix.tsx

### `export function BoardMatrix({ tasks, diaryEntries, projects }: BoardMatrixProps) {`

Urgency/importance on each task are the source of truth (set via the
inline dropdowns on the row, no drag-and-drop) — this view only buckets
them into the 2x2 grid. A task missing either axis stays out of the grid
entirely, shown in a separate strip below so nothing silently disappears.

## board-task-row.tsx

### `export function BoardTaskRow({ task, allTasks, diaryEntries, projects }: BoardTaskRowPr...`

Checking a task strikes it through and keeps the row in place — never
removed or deleted. Local optimistic state so the strike is instant; the
prop resyncs it once the server action's revalidatePath lands.

## category-tag-editor.tsx

### `const CATEGORIES = ["buy", "health", "learn", "research", "stuck", "other"] as const;`

Fixed category set for the board's own create/edit UI only — the backend
column stays free text so existing #hashtag categories from whatnow's
capture parser keep working untouched.

### `export function CategoryTagEditor({ task }: CategoryTagEditorProps) {`

Both fields optional, patch fires on change — no save button, never blocks
saving the task itself.

## link-chips.tsx

### `function LinkPicker({ task, allTasks, diaryEntries, projects, open, onOpenChange }: Lin...`

Minimal link target picker: type tabs + a combobox over already-loaded
page data (personal-scale lists) — no search endpoint needed.

## template-dialogs.tsx

### `export function TemplateControls({ templates }: TemplateControlsProps) {`

Trigger row above the board: pick a saved template to fill in (creates one
new task, the template itself never changes) or save a new one.

### `function TemplateFormDialog({ template, onOpenChange }: TemplateFormDialogProps) {`

Renders one input per saved field, fills them in, creates a new task —
the saved template row itself is never mutated by this.

### `function TemplateSaveDialog({ open, onOpenChange }: TemplateSaveDialogProps) {`

The only place templates are authored: a name + a repeatable field-list
editor (label + kind, add/remove row).

## urgency-importance-menu.tsx

### `export function UrgencyImportanceMenu({ task }: UrgencyImportanceMenuProps) {`

Two inline dropdowns (no drag-and-drop, per requirement 5) that set the
2x2 matrix axes. Either can be cleared independently via "Not set" — a
task missing either axis stays list-only in the matrix tab.
