# frontend/components/learning/notebook

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## activity-bar.tsx

### `<span className="whitespace-nowrap lg:sr-only">{label}</span>`

Below lg the bar is a horizontal strip on a touch screen, where hover tooltips never show, so each view shows its
label next to the icon. From lg up it is the vertical icon bar and the label is screen-reader text plus the tooltip.

## Headings

The hub layout owns the page's only h1 ("My learning"; screen-reader only when the explorer replaces the header).
Subject and concept pages title themselves with h2 and their sections with h3.

## add-section.tsx

### `export function AddSection({ concept }: { concept: string }) {`

Adds one block to the concept; a block that repeats an existing one is refused by the server.

## concept-rail.tsx

### `export function ConceptRail({ detail }: { detail: ConceptDetail }) {`

What the learner's other work says about the concept: due revisions, mistakes, and attempts per Claude client.

## notebook-sidebar.tsx

### `export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {`

Every concept, grouped by subject or status, with a search box; the open concept is marked.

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
