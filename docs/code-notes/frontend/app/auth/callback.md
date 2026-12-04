# frontend/app/auth/callback

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `const OAUTH_NONCE_COOKIE = "oauth_nonce";`

Set by the Go OAuth redirect (backend/internal/auth/social.go).

### `export async function GET(req: NextRequest) {`

Receives the one-time exchange token from the Go OAuth callback redirect,
exchanges it for full session cookies, and sends the browser to the app.

### `const appUrl = process.env.NEXT_PUBLIC_APP_URL ?? req.url;`

Anchor redirects to the canonical app origin, not req.url — req.url is
whatever host the request actually landed on (e.g. the frontend
container's internal 0.0.0.0:3000 dev-server origin if Caddy was
bypassed), which would bounce the browser to a URL it can't use again.

### `(await cookies()).delete(OAUTH_NONCE_COOKIE);`

Single use: clear it whatever the outcome so a replayed link cannot reuse it.

### `const mfaStep = await startMfaStep(body);`

MFA-enabled and privileged accounts finish sign-in on the second step page.

### `await forwardSetCookies(res.headers);`

Forward auth cookies (access_token, refresh_token, csrf_token) from Go to
the browser's Next.js origin via the server-side cookie store.

### `const legalRedirect = await resolveLegalGateRedirect(apiUrl, res.headers);`

Same platform-level terms/privacy gate the password and passkey flows
apply — without this, social sign-in would skip re-acceptance on a
policy-version bump.
