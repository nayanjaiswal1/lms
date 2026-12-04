# frontend/components/captures

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## capture-promote-dialog.tsx

### `export function CapturePromoteDialog({ capture, open, onOpenChange }: CapturePromoteDia...`

Fetches the capture's live similar_entries on open (client-only interaction,
no Server Component equivalent for "refetch when this dialog opens") and
lets the reviewer edit the AI's suggestion before promoting it into the
journal (kind=note) or an SRS flashcard (kind=question).

## capture-upload-form.tsx

### `function itemsFromPaste(text: string): string[] {`

One or more lines that all look like http(s) URLs -> one link item each.
Anything else -> the whole paste is one raw-HTML/text item (splitting a
single pasted HTML document by newline would break it apart).

### `export function CaptureUploadForm() {`

Two ways in: pick files (screenshots/PDFs, multiple at once) or paste
text (one or more links, one per line, or a single raw-HTML blob). Both
hit the same POST /api/captures batch endpoint — see docs/captures.md.
