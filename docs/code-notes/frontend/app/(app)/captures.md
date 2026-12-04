# frontend/app/(app)/captures

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function uploadCapturesAction(formData: FormData): Promise<ActionResult<Ca...`

One or more files (image/pdf) in a single multipart batch — the backend
creates one Capture row + one processing job per file, so one bad file
doesn't block the rest (see docs/captures.md).

### `export async function createCapturesAction(items: string[]): Promise<ActionResult<Captu...`

items are whatever the user pasted — each is routed server-side to either
a link fetch (http/https) or a raw-HTML extraction (anything else), mixed
freely in one batch.
