# frontend/

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## next.config.ts

### `function buildSecurityHeaders() {`

Content-Security-Policy is per-request (nonce) and set in proxy.ts via lib/csp.ts.

### `{ key: "X-DNS-Prefetch-Control", value: "on" },`

Prevent DNS prefetching leaking visited URLs

### `{ key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preloa...`

Force HTTPS for 2 years, include subdomains

### `{ key: "X-Frame-Options", value: "DENY" },`

Block iframe embedding (clickjacking)

### `{ key: "X-Content-Type-Options", value: "nosniff" },`

Prevent MIME-type sniffing

### `{ key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },`

Limit referrer info sent cross-origin

### `{ key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },`

Disable unused browser APIs

### `output: "standalone",`

Bundles a minimal `.next/standalone` server — required by frontend/Dockerfile's
production runtime stage. No effect on `next dev`.

### `allowedDevOrigins: process.env.NEXT_ALLOWED_DEV_ORIGINS?.split(",").map((h) => h.trim()...`

Next dev blocks the HMR websocket (`/_next/webpack-hmr`) for any request
whose origin isn't localhost — silently breaks live-reload (page loads,
edits never appear) when testing from a phone or another LAN device.
Comma-separated hosts in NEXT_ALLOWED_DEV_ORIGINS (LAN IP, Tailscale name).

### `turbopack: { root: projectRoot },`

Pins the workspace root explicitly. Without this, Turbopack's own root-inference
(walking up from this directory looking for a lockfile) can pick the wrong
ancestor when more than one lockfile is present (this repo has both
package-lock.json and pnpm-lock.yaml in this same directory) and then fail with
"Next.js package not found" because it's resolving node_modules relative to the
wrong root.

### `transpilePackages: ["postcss", "@nayanjaiswal1/kit"],`

postcss (pulled in by sanitize-html) is on Next default server-external list.
Turbopack loads it through a hashed alias it writes while compiling, which the
already-running Bun dev server cannot resolve (every lesson page 500s).
Bundling it removes the alias.

### `{ source: NOINDEX_SOURCE, headers: [{ key: "X-Robots-Tag", value: "noindex, nofollow" }...`

Flow steps and token links: reachable, never worth a search result.

### `async redirects() {`

Legacy /projects UI was replaced by Workspaces.

### `{ source: "/admin/labs/platform-labs", destination: "/platform/labs", permanent: true },`

The platform-owner labs page moved under the platform console.

### `{ source: "/paths/public", destination: "/paths", permanent: true },`

The guest view of a public path used to live under /paths/public; shared links keep working.

### `{ source: "/teach/debug-labs/:path*", destination: "/teach/labs/:path*", permanent: tru...`

The lab builder moved when "debug lab" and "lab" became one concept.

### `{ source: "/weekly-recap", destination: "/learning/recap", permanent: true },`

The weekly recap became a tab of My learning; sent emails link the old address.

### `{ source: "/highlights", destination: "/learning/highlights", permanent: true },`

Saved highlights became a tab of My learning.

### `{ source: "/journal", destination: "/diary/journal", permanent: true },`

The learning journal became the second view of /diary.

### `{ source: "/mistakes", destination: "/learning/revision", permanent: true },`

Mistakes became cards in the one revision queue.

### `{ source: "/review", destination: "/learning/revision", permanent: true },`

Revision became a tab of My learning; sent emails link the old address.

### `{ source: "/batches/:id/people", destination: "/groups/:id", permanent: true },`

Batches, cohort groups and cohorts became one Groups area (the roster page is the group's root).

### `async rewrites() {`

Mirrors Caddyfile.dev's routing table so backend routes also resolve
when Next.js is hit directly (e.g. `pnpm dev` on :3000), not just through
Caddy on :80. Same BACKEND_URL every server action already uses.

### `typescript: { ignoreBuildErrors: false },`

Catch TypeScript errors at build time

### `experimental: {`

Client router cache: Next 15+ defaults dynamic pages to 0s, so every
back/forward or revisit re-renders on the server and refetches. Keep a
visited page for 30s; server actions calling revalidatePath/refresh still
bust it immediately after a mutation.

### `optimizePackageImports: ["framer-motion", "@tiptap/react", "cmdk"],`

Import only the framer-motion / tiptap pieces a page uses, not the whole package.

## proxy.ts

### `const UNTRACKED_PATHS = new Set<string>([ROUTES.LAST_VISITED, ROUTES.LAST_VISITED_RESET...`

Pages that are a step in a flow, not somewhere to resume.

### `const PUBLIC_EXACT_PATHS = new Set([`

Deny-by-default: every route requires a session unless it's listed here.
Getting this list wrong in the "too short" direction just makes an
unauthenticated visit to that one page bounce to /login when it shouldn't —
annoying but obvious and easy to fix. Getting it wrong the other way (an
entry too broad) is the direction that actually matters, so keep entries as
narrow/exact as the route allows. Real authorization is still enforced by
the Go backend regardless of this list; this proxy only decides whether
the friendly silent-refresh flow applies before a server component would
otherwise hit a raw 401.

### `"/login",`

org marketing landing — distinct from the authenticated /org/create, /org/settings, /org/setup routes below

### `"/register",`

second sign-in step — the session does not exist yet

### `"/demo",`

"Back to home" on the 404 page, which signed-out visitors see too; without a session it only clears the cookie

### `])`

setup instructions fetched by AI coding tools; static text, no user data

### `const PUBLIC_PREFIXES = [`

Prefix matches — for route segments with dynamic children ([token], [uuid],
[code], [...path]) or where nested auth is out of scope for this gate.

### `"/demo/tour/", // public demo tour tabs: /demo/tour/<tab>[/<selection>]`

OAuth redirect target — fires before any session cookie exists

### `"/calendar/invite/", // (public) route group — public calendar-invite acceptance link`

public demo tour tabs: /demo/tour/<tab>[/<selection>]

### `"/certificates/", // (public) route group — public certificate verification link`

(public) route group — public calendar-invite acceptance link

### `"/hire/", // (public) route group — public hiring-code landing link`

(public) route group — public certificate verification link

### `"/join/", // (public) route group — public project-workspace share-link landing page`

(public) route group — public hiring-code landing link

### `"/api/", // Route handlers do their own auth + return JSON 401s; a redirect here would ...`

(public) route group — public project-workspace share-link landing page

### `]`

Route handlers do their own auth + return JSON 401s; a redirect here would break fetch() callers expecting JSON

### `const COURSE_LEARN_PATH = /^\/courses\/[^/]+\/learn(\/.*)?$/`

A course's learn pages are public only when the course itself opted in
(courses.is_public) — unlike PUBLIC_PREFIXES' static list, that can't be
decided from the path alone, so it isn't handled by isPublicPath. Instead
proxy() below lets a visitor with NO session cookies at all through
unauthenticated, and the page itself (getPublicCourseTree) does the real
is_public check, notFound()-ing for anything else — same trust model as
the /paths/<slug> rule below, this proxy was never the source of truth for
access. Anyone who has ever logged in (an access or refresh token cookie
present, even expired) still goes through the normal silent-refresh /
login-redirect flow below, so an authenticated visitor's expired token on
this route still gets refreshed like on any other protected page instead
of silently being treated as anonymous.

### `function isPublicPath(pathname: string): boolean {`

Routes in PUBLIC_VIEW_ROUTES (lib/public-view.ts) follow the same trust model as COURSE_LEARN_PATH: a visitor
with no session cookies at all passes, and the page decides what they see (the guest view of a public item,
or /login).

### `function jwtExpired(token: string): boolean {`

Decode JWT expiry from the payload without verifying the signature.
Returns true if the token is expired or unparseable.

### `} catch {`

15s early margin

### `function loginRedirect(request: NextRequest): NextResponse {`

Builds a /login redirect that preserves the original path + query in `next`,
instead of leaking the original search params onto the /login URL itself.

### `function syncLastPage(request: NextRequest, page: string, event: NextFetchEvent): void {`

Pushes the page to the backend so "last visited" also works on another
device. Runs after the response (waitUntil) and is best-effort: the cookie is
the source of truth on this browser.

### `function trackLastPage(request: NextRequest, response: NextResponse, event: NextFetchEv...`

Remembers the last authenticated page the user viewed (full navigations and
client-side RSC navigations; not prefetches) for the "last visited" landing.

### `if (request.headers.get("sec-fetch-dest") !== "document" && !request.headers.has("rsc")...`

Only page views: images, fonts and fetches (sec-fetch-dest image/empty/...) must not become the "last page".

### `function appendSetCookies(response: NextResponse, setCookies: string[]): NextResponse {`

Appends the backend's raw Set-Cookie headers. Must run after every
response.cookies.set() on the same response: NextResponse.cookies rebuilds
the whole Set-Cookie list from its own map on each set(), silently dropping
headers appended before it. Appending the refreshed auth cookies before
trackLastPage() set the last-page cookie lost the rotated refresh_token, so
the browser kept replaying the old one until reuse detection revoked the
session.

### `async function refreshWithRetry(`

POSTs /api/auth/refresh, retrying only on a network error or 5xx: a backend
restart (dev live-reload, rolling deploy) takes a few seconds, and treating
that as a rejected session logs the user out. A 2xx/4xx is returned as-is,
since a 401 is the backend's real "session is dead" answer. Throws after the
last attempt fails. Entry pages (/, /org, /login, /register) get one attempt: there a
failed refresh only means the page renders signed out, and the proxy holds the
navigation with nothing on screen while it waits, so the retries' 1.5 s gaps
kept /login blank for seconds after a redirect (QA #593).

### `...clientHeaders,`

Preserve the browser's address and user agent (lib/forwarded-client.ts) so
the backend's auth rate limiter does not bucket every user behind this
server's own IP and the rotated session keeps the real device.

### `signal: AbortSignal.timeout(5000),`

Bound each attempt: an unbounded fetch blocks every navigation with
nothing on screen (no loading.tsx fires for a redirect).

### `request.headers.set(GUEST_SHELL_HEADER, "1")`

Tells the layout (AdaptiveShell) to use the slim public shell. Only a hint: the shell also requires no
signed-in user, and a forged header only changes the sender's own page.

### `const isEntryPage = SIGNED_IN_REDIRECT_PATHS.has(pathname)`

Sign-in entry pages redirect a signed-in user to the app, which needs a live access token: with only the
refresh token left they must refresh here too, or the page sees a 401 and shows a signed-out view.

### `if (!sessionStale) return trackLastPage(request, NextResponse.next({ request }), event)`

Token present and not expired — let through immediately.

### `if (!refreshToken) {`

No refresh token. A public view route renders as a guest; a known app path redirects to login; an unknown path
renders the 404 instead of asking a visitor to sign in to a page that does not exist.

### `function guestView(request: NextRequest): NextResponse {`

Drops the stale auth cookies from the request so the page renders the guest view, used when a public view route's
session is missing or its refresh failed.

### `const backendUrl = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL`

Access token missing or expired — attempt a silent refresh.

### `return isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)`

Misconfiguration must not open the gate. Letting the request through
rendered a protected page for a caller whose session could not be
established — the server components behind it re-check, but this gate
should not be the thing relying on that.

### `const denied = isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)`

Forward the backend's cookie clearing (sent on reuse detection) so the
browser drops the dead refresh token instead of replaying it on every
later navigation. An entry page is public: show it signed out.

### `const setCookies = refreshRes.headers.getSetCookie()`

Refresh succeeded. Forward the new cookies into *this* request instead
of redirecting: request.cookies.set() rewrites the Cookie header that
NextResponse.next({ request }) forwards downstream, so the Server
Components rendering this same response already see the fresh
access_token via cookies() — no second navigation round trip. The
browser still gets the real Set-Cookie headers (with their original
attributes) so subsequent requests carry the refreshed token too.

### `if (isEntryPage) return NextResponse.next({ request })`

Backend unreachable (restart, rolling deploy, dropped tunnel) after the
retries. The session is intact, so do not send the user to /login, which
reads as a logout and drops their page; fail closed with a retryable 503.
The gate still never opens: no refreshed session, no protected page.

### `export async function proxy(request: NextRequest, event: NextFetchEvent): Promise<NextR...`

Per-request nonce CSP: the policy goes on the request (Next.js reads the nonce
from it and stamps its own scripts) and on the response (the browser enforces it).

### `if (isPageRequest(request) && !response.headers.has("Cache-Control")) response.headers....`

Next marks every dynamic page and its RSC payload `no-store`, which stops the browser restoring the page from the back/forward cache.
The HTML is per-user and private either way; `no-cache` still revalidates on a normal visit. Next keeps a Cache-Control that is already set.
`no-transform` stops Cloudflare Email Address Obfuscation rewriting addresses in the HTML to "[email protected]" (it skips responses carrying it, per Cloudflare's Scrape Shield docs); Next compresses the response itself (QA #794).

### `function isPageRequest(request: NextRequest): boolean {`

A browser navigation to a page or the RSC fetch Next makes for one (navigation, prefetch); not an API call or asset.
Both come back `no-store` otherwise, and a `no-store` fetch response also disables the back/forward cache.

## vite.config.ts

### `[`

the enrolled course page is the paths list over a course's sections (components/courses/course-tracker.tsx)

### `files: ["app/api/tasks/**", "app/api/ai-drafts/**", "app/api/org-assignments/**", "ap...`

account-actions: the switch response sets session cookies and its body feeds resolveLoginDestination, so the raw Response is needed.
lib/server/csv-proxy.ts (org-reports, course-analytics and recap exports), org-assignments/export: the response is a streamed text/csv download, not a JSON envelope.
org-data: the response is a streamed application/zip download, not a JSON envelope.

## next.config.ts

### `turbopack.resolveAlias["monaco-vim"]`

The package's main file loads Monaco through an AMD-only path that fails the production build. The UMD file is the same code already bundled.
