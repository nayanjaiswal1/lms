# frontend/app/org/create

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `let response: Response;`

authFetchWithCookies instead of apiAction: needs the raw Response for
the 409 slug-taken status check below AND for forwardSetCookies() (org
creation switches the caller's active org, which re-issues
access_token) — apiAction only returns {ok, data, error} and never
captures Set-Cookie.

## create-org-form.tsx

### `const SLUG_RE = /^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/;`

─── Schema ───────────────────────────────────────────────────────────────────

### `function slugify(value: string): string {`

─── Slug helpers ─────────────────────────────────────────────────────────────

### `const INITIAL_STATE: CreateOrgState = {};`

─── Component ────────────────────────────────────────────────────────────────

### `const idempotencyKey = useId();`

Stable per-mounted-dialog key (useId), so resends of the same submit share
one idempotency key without impure Date.now/Math.random in the render.
