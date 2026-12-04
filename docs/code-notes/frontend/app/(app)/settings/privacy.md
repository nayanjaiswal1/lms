# frontend/app/(app)/settings/privacy

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export interface StepUp {`

Re-verification the backend requires before export and deletion.

### `export async function deleteMyAccountAction(stepUp: StepUp): Promise<ActionResult> {`

Mirrors app/actions/logout-action.ts's cookie-clearing — deletion already
killed the session server-side (session_version bump), this just drops
the now-invalid cookies from the browser too.
