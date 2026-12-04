# frontend/lib/preferences

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## save-status.ts

### `let state: SaveState = "idle"`

One status for every preference save on the page (account preferences and
interface preferences use separate savers but show one indicator).

### `export function trackSave<A extends unknown[]>(`

Wraps a send so the shared status follows it.

## saver.ts

### `let confirmed: Partial<PreferenceValues> = {}`

What the server is known to hold after this page's own saves; used to roll the screen back when a save fails.

### `export function queuePreferences(changes: Partial<PreferenceValues>, saved: Partial<Pre...`

Queues changes: merged with others made within ~400 ms and sent as one request. Browser only.

## types.ts

### `export interface PreferenceValues {`

Preference fields saved to the account through `PATCH /api/profile/me`.

### `notifications: Record<string, unknown>`

Whole map: the backend replaces it, so every send carries all keys.
