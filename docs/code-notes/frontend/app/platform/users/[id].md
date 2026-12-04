# frontend/app/platform/users/[id]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setUserStatusAction(`

Suspends or restores the account in every org; a suspension signs the user out at once.

### `export async function resetUserMfaAction(userId: string): Promise<ActionResult> {`

Removes the authenticator app and recovery codes so the user can set 2FA up again.

### `export async function revokeUserSessionsAction(userId: string): Promise<ActionResult> {`

Signs the user out on every device.

### `export async function resendUserVerificationAction(userId: string): Promise<ActionResul...`

Emails the user a fresh verification link.

### `export async function removeUserPasskeyAction(userId: string, passkeyId: string): Promi...`

Removes one passkey.

## confirm-action-button.tsx

### `action: () => Promise<ActionResult>;`

A server action already bound to the user (and passkey) it acts on.

### `export function ConfirmActionButton({`

A support action that asks for confirmation first, then reports the outcome in a toast.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the signed-in owner's live view of an account; nothing to prerender.

## status-control.tsx

### `export function StatusControl({ userId, name, suspended }: StatusControlProps) {`

Suspends the account in every org (with an optional reason), or restores it.

## view-as-button.tsx

### `export function ViewAsButton({ userId, name }: ViewAsButtonProps) {`

Opens a read-only, 30-minute view of the account; a reason is required and kept in the audit log.
