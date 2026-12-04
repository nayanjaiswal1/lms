# frontend/lib/revision-content

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function uploadRevisionFileAction(formData: FormData): Promise<ActionResul...`

Images and PDFs go through the generic course upload endpoint (courses.edit).
