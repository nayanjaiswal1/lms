# frontend/app/(app)/settings/security

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `const result = await apiAction("POST", "/api/auth/change-password", {`

The backend revokes every session and answers with fresh cookies for this
one; apiAction forwards them to the browser.

### `export async function revokeSessionAction(id: string): Promise<ActionResult<{ revoked_c...`

Signs out one device. Revoking the current device ends this session, so go to login.
