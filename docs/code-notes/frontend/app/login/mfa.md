# frontend/app/login/mfa

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `const INVALID_CODE_MESSAGE = "Invalid code.";`

The backend answers a wrong code with exactly this message; any other 401
means the challenge itself expired or was already spent.

### `return {`

Keep the challenge cookie: deleting it re-renders /login/mfa, which then
redirects to /login and unmounts the recovery-codes screen. It is single-use
server-side and expires on its own (see TTL_SECONDS).
