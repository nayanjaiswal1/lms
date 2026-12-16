# frontend/components/learning/notebook

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## add-section.tsx

### `export function AddSection({ concept }: { concept: string }) {`

Adds one block to the concept; a block that repeats an existing one is refused by the server.

## concept-rail.tsx

### `export function ConceptRail({ detail }: { detail: ConceptDetail }) {`

What the learner's other work says about the concept: due revisions, mistakes, and attempts per Claude client.

## notebook-sidebar.tsx

### `export function NotebookSidebar({ concepts }: NotebookSidebarProps) {`

An explorer tree like VS Code's: each subject is a folder (`<details>`, open when it holds the current topic or a search is typed), each topic a file row under an indent guide, with due counts. Grouping by status was removed: subjects are the only grouping, so the backend no longer stores `notebook_group`. In edit mode each row shows its rename/move menu.

## section-block.tsx

### `export function SectionBlock({ section, view, first, last, onField, onMove, onDelete }:...`

One block of the concept page: read as text, or edited in place.

### `const text = (field: "title" | "body", value: string) => {`

The server needs both title and text, so an emptied box is not sent.

## section-editor.tsx

### `export function SectionEditor({ concept, sections, saved }: SectionEditorProps) {`

The concept page as blocks. A change shows at once; changes made within a moment go to the server as one
request; if it fails, only the changes in that request go back to what the server holds.

### `setEpochs((e) => bump(e, items));`

The text boxes of a block whose edit failed still hold what was typed; remount just those with the server's text.
