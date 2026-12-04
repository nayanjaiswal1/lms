# frontend/components/library

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## library-browser.tsx

### `export function LibraryBrowser({ initialPage }: LibraryBrowserProps) {`

Standalone /library page — same list/filter/preview/Try as the picker
dialog, plus "Add to course…" (pick course, then section) since there's
no section already in scope here.

### `useEffect(() => {`

Query comes from the top-bar search (`?q=`).

## library-picker-dialog.tsx

### `export function LibraryPickerDialog({ sectionId, open, onOpenChange, onAdded }: Library...`

Filters + results on the left, preview/Try/Add on the right. Position is
never asked here — Attach appends at the end of the section when the
caller omits it, which is what course-builder-menu.tsx's "Add from
library" always does (see docs/debug-labs.md's Part 3 implementation
notes for the per-slot-position deviation).
