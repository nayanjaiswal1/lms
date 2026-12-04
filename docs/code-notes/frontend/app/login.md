# frontend/app/login

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export interface LoginState {`

Result surfaced back to the form via useActionState.
error       — top-level failure (bad credentials, rate limit, network…)
fieldErrors — per-field messages (only hit if a request bypasses client validation)

### `const parsed = loginSchema.safeParse({`

1. Validate at the boundary — same schema the client used.

### `let apiUrl: string;`

BACKEND_URL is the private server-to-server URL (never sent to the browser).
Falls back to NEXT_PUBLIC_API_URL for simple single-host setups.

### `let response: Response;`

2. Exchange credentials with the Go API.

### `const next = safeNextPath(formString(formData, "next"));`

3. Re-emit the auth cookies the API set, then route into the app.
redirect() throws NEXT_REDIRECT, so it must run outside any try/catch.

### `const mfaStep = await startMfaStep(body, next);`

Accounts with MFA (and privileged roles, which must have it) get a
challenge instead of a session — no cookies were minted yet.

### `interface WebAuthnLoginBeginResult {`

── Passkey (WebAuthn) sign-in ────────────────────────────────────────────────
begin uses the normal authenticated-fetch helper — the endpoint is public
and mints no cookies. finish DOES mint cookies (same as loginAction step 2
above), so it needs the same raw-fetch + forwardSetCookies treatment;
apiAction swallows response headers and can't carry Set-Cookie through.
Unlike loginAction, finish is invoked directly from a client component
(not dispatched through useActionState's form action), so it returns the
destination instead of calling redirect() itself — relying on a bare
server-action call to propagate a thrown redirect back through a manual
try/catch in the caller is fragile. The button navigates on success.

## page.tsx

### `const adding = params.add === "1";`

Cookie presence is not a session: a revoked/rotated-secret token still
passes the proxy's expiry check, and /dashboard bounces it back here.
Only redirect when the backend actually resolves the user.
?add=1 is "add another account": a signed-in user stays to sign in as someone else.
