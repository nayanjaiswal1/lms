# frontend/lib/wiki

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function movePageAction(`

Reparent/reorder via the page PATCH; a null parent moves it to the space root.

### `export async function uploadWikiImageAction(formData: FormData): Promise<ActionResult<{...`

Wiki image embeds reuse the generic upload endpoint (see frontend/CLAUDE.md
"File upload pattern") — no wiki-specific upload route on the backend.
