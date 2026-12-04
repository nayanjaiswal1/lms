# frontend/lib/client

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## account-sync.ts

### `const CHANNEL_NAME = "mindforge-account";`

Cross-tab account sync. One account is active per browser, so a switch in one
tab leaves every other tab rendered for the previous account. The switching
tab broadcasts; other tabs (and any API call answered 409 by the backend's
X-Account-Id check) flag themselves stale and show a blocking reload screen.

### `name: string | null;`

Name of the account now active, when known (a 409 does not say).

### `let switching: string | null = null;`

Name of the account a switch is in flight to; the overlay stays up until the page unloads.

### `let manageOpen = false;`

Manage-accounts dialog; its trigger lives in a menu that unmounts on select, so the open flag lives here.

### `export function renderedAccountId(): string | null {`

The account this page was rendered for (see AccountSyncGuard).

### `if (switching !== null) return;`

The tab doing the switch is about to navigate; its own broadcast (same-context channels
hear each other) or a 409 from an in-flight call must not pop the reload dialog over the overlay.

## api.ts

### `function csrfToken(): string {`

csrf_token is deliberately not httpOnly (double-submit cookie pattern) so
client components can read and echo it back — see backend RequireCSRF.

### `function headersToRecord(headers: HeadersInit | undefined): Record<string, string> {`

Always same-origin (relative /api/...), proxied to the backend by
next.config.ts's rewrites(). The auth cookie is minted first-party on the
frontend's own domain (see lib/server/set-cookie.ts), so a client-side
fetch straight to NEXT_PUBLIC_API_URL is cross-site and never carries it —
SameSite=Lax silently drops it, producing a 401 with no Cookie header at
all (see backend/internal/auth/handler.go's cookie config).

### `let refreshing: Promise<boolean> | null = null`

One refresh at a time: parallel 401s share the same request, so the rotating
refresh token is spent once and the others reuse its result.

### `function accountHeader(): Record<string, string> {`

Tells the backend which account this page was rendered for; it answers 409
when another tab switched accounts since (see lib/client/account-sync.ts).

### `if (!(await refreshSession())) return null`

The access token expired mid-page: refresh once and retry. Anonymous
viewers get the same null as before when the refresh fails.

## report-error.ts

### `interface ReportableError {`

Sends a crash from an error boundary to POST /api/client-errors. The backend
scrubs and bounds the payload again; this side only sends what is needed to
find the failure: message, stack, Next's digest, the pathname (no query
string) and the build. No user data, cookies or tokens are attached.

### `const reported = new WeakSet<object>()`

A boundary can re-render the same error several times; report each once.

### `try {`

Reporting must never throw into the page that is already broken.

### `}`

fall through to fetch
