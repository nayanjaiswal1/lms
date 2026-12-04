# frontend/app/(app)/settings/preferences

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `notifications: z.record(z.string().max(40), z.unknown()),`

The backend replaces the whole map, so keys this page does not know (and their values) must pass through.

### `export async function savePreferencesAction(`

Saves a merged batch of preference changes in one request. Omitted fields stay as they are on the server.
