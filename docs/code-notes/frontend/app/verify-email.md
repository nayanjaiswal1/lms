# frontend/app/verify-email

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function verifyEmailAction(`

Verifies by the emailed link token, or by the 6-digit code plus the address
it was sent to. The backend accepts either; the form decides which to send.

### `export async function resendVerificationAction(`

The backend answers 200 whether or not the address exists (no enumeration),
so "sent" only means the request was accepted.

## auto-submit.tsx

### `useEffect(() => {`

One-time DOM interaction on mount — the only valid useEffect in this codebase.
We auto-submit because the token arrives via URL from the email link and the
user doesn't need to copy-paste anything; the verification should be seamless.

## verify-form.tsx

### `email: string;`

Known after registering; when empty (page opened directly) the user types it.
