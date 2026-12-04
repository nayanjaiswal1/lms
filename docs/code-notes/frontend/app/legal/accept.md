# frontend/app/legal/accept

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function acceptLegalDocsAction(`

Accepts every doc_type in docTypes (one POST each — the table is
append-only per document, there's no batch endpoint) then redirects. Only
two doc types exist today (terms, privacy), so a loop of two requests is
simpler than adding a bulk-accept API for it.

## page.tsx

### `function copyrightYear(): number {`

Outside the component so the render stays pure (react-hooks/purity).
