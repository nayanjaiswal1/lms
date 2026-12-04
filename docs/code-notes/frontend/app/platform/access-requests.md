# frontend/app/platform/access-requests

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## access-settings.tsx

### `function createSaver(initial: AccessSettings, rollback: (settings: AccessSettings) => v...`

Saver that remembers what the server holds, so a failed save rolls the screen back to it.

### `export function AccessSettingsPanel({ initial }: AccessSettingsPanelProps) {`

Sign-up mode and this admin's new-request email, saved as one debounced batch with optimistic UI.

## actions.ts

### `export async function reviewAccessRequestAction(id: string, decision: "approve" | "decl...`

Approve queues an ordinary learner invite into the default org; decline just closes the request.

### `export async function saveAccessSettingsAction(changes: {`

Saves the sign-up mode and/or this admin's new-request email preference in one batch.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the signed-in admin's queue and the live sign-up mode; the image build has no backend to prerender against.
