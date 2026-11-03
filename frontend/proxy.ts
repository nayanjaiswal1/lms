import { NextResponse } from "next/server"
import type { NextFetchEvent, NextRequest } from "next/server"
import { LAST_PAGE_COOKIE, LAST_PAGE_SYNC_COOKIE, LAST_PAGE_SYNC_INTERVAL_MS } from "@/lib/constants"
import ROUTES from "@/lib/routes"
import { GUEST_SHELL_HEADER } from "@/lib/constants"
import { isPublicViewRoute } from "@/lib/public-view"
import { buildCsp, generateNonce } from "@/lib/csp"

// Pages that are a step in a flow, not somewhere to resume.
const UNTRACKED_PATHS = new Set<string>([ROUTES.LAST_VISITED, ROUTES.LAST_VISITED_RESET, ROUTES.ONBOARDING, ROUTES.ORG_SELECT])
const LAST_PAGE_MAX_AGE = 60 * 60 * 24 * 365

// Deny-by-default: every route requires a session unless it's listed here.
// Getting this list wrong in the "too short" direction just makes an
// unauthenticated visit to that one page bounce to /login when it shouldn't —
// annoying but obvious and easy to fix. Getting it wrong the other way (an
// entry too broad) is the direction that actually matters, so keep entries as
// narrow/exact as the route allows. Real authorization is still enforced by
// the Go backend regardless of this list; this proxy only decides whether
// the friendly silent-refresh flow applies before a server component would
// otherwise hit a raw 401.
const PUBLIC_EXACT_PATHS = new Set([
  "/",
  "/org", // org marketing landing — distinct from the authenticated /org/create, /org/settings, /org/setup routes below
  "/login",
  "/login/mfa", // second sign-in step — the session does not exist yet
  "/register",
  "/forgot-password",
  ROUTES.RESET_PASSWORD,
  "/verify-email",
  ROUTES.LAST_VISITED_RESET, // "Back to home" on the 404 page, which signed-out visitors see too; without a session it only clears the cookie
  "/demo",
  "/demo/tour",
  "/legal/terms",
  "/legal/privacy",
  "/legal/refund-policy",
  "/legal/grievance",
  "/legal/security",
  "/legal/cookies",
  "/legal/acceptable-use",
  "/legal/dpa",
  ROUTES.CONTACT,
  "/agent-setup.md", // setup instructions fetched by AI coding tools; static text, no user data
])

// Public pages that send a signed-in user on to the app (their page does the redirect).
const SIGNED_IN_REDIRECT_PATHS = new Set(["/", "/org", "/login", "/register"])

// Prefix matches — for route segments with dynamic children ([token], [uuid],
// [code], [...path]) or where nested auth is out of scope for this gate.
const PUBLIC_PREFIXES = [
  ROUTES.AUTH_CALLBACK, // OAuth redirect target — fires before any session cookie exists
  "/demo/tour/", // public demo tour tabs: /demo/tour/<tab>[/<selection>]
  "/calendar/invite/", // (public) route group — public calendar-invite acceptance link
  "/certificates/", // (public) route group — public certificate verification link
  "/hire/", // (public) route group — public hiring-code landing link
  "/join/", // (public) route group — public project-workspace share-link landing page
  "/api/", // Route handlers do their own auth + return JSON 401s; a redirect here would break fetch() callers expecting JSON
]

// A course's learn pages are public only when the course itself opted in
// (courses.is_public) — unlike PUBLIC_PREFIXES' static list, that can't be
// decided from the path alone, so it isn't handled by isPublicPath. Instead
// proxy() below lets a visitor with NO session cookies at all through
// unauthenticated, and the page itself (getPublicCourseTree) does the real
// is_public check, notFound()-ing for anything else — same trust model as
// the /paths/<slug> rule below, this proxy was never the source of truth for
// access. Anyone who has ever logged in (an access or refresh token cookie
// present, even expired) still goes through the normal silent-refresh /
// login-redirect flow below, so an authenticated visitor's expired token on
// this route still gets refreshed like on any other protected page instead
// of silently being treated as anonymous.
const COURSE_LEARN_PATH = /^\/courses\/[^/]+\/learn(\/.*)?$/

// Routes in PUBLIC_VIEW_ROUTES (lib/public-view.ts) follow the same trust model as COURSE_LEARN_PATH: a visitor
// with no session cookies at all passes, and the page decides what they see (the guest view of a public item,
// or /login).

function isPublicPath(pathname: string): boolean {
  if (PUBLIC_EXACT_PATHS.has(pathname)) return true
  return PUBLIC_PREFIXES.some((p) => pathname.startsWith(p))
}

// Decode JWT expiry from the payload without verifying the signature.
// Returns true if the token is expired or unparseable.
function jwtExpired(token: string): boolean {
  try {
    const parts = token.split(".")
    if (parts.length !== 3) return true
    const pad = parts[1].length % 4
    const b64 = parts[1].replace(/-/g, "+").replace(/_/g, "/") + "=".repeat(pad ? 4 - pad : 0)
    const payload = JSON.parse(atob(b64)) as { exp?: number }
    if (!payload.exp) return true
    return Date.now() / 1000 >= payload.exp - 15   // 15s early margin
  } catch {
    return true
  }
}

// Builds a /login redirect that preserves the original path + query in `next`,
// instead of leaking the original search params onto the /login URL itself.
function loginRedirect(request: NextRequest): NextResponse {
  const next = request.nextUrl.pathname + request.nextUrl.search
  const url = request.nextUrl.clone()
  url.pathname = "/login"
  url.search = ""
  url.searchParams.set("next", next)
  return NextResponse.redirect(url)
}

// Pushes the page to the backend so "last visited" also works on another
// device. Runs after the response (waitUntil) and is best-effort: the cookie is
// the source of truth on this browser.
function syncLastPage(request: NextRequest, page: string, event: NextFetchEvent): void {
  const backendUrl = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL
  const accessToken = request.cookies.get("access_token")?.value
  if (!backendUrl || !accessToken) return
  const csrfToken = request.cookies.get("csrf_token")?.value ?? ""
  event.waitUntil(
    fetch(`${backendUrl}/api/profile/me`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        // eslint-disable-next-line no-restricted-syntax -- Proxy can't import lib/server/api.ts (next/headers-backed); same precedent as the refresh call below.
        Cookie: `access_token=${accessToken}; csrf_token=${csrfToken}`,
        "X-CSRF-Token": csrfToken,
      },
      body: JSON.stringify({ last_page: page }),
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    }).catch(() => undefined),
  )
}

// Remembers the last authenticated page the user viewed (full navigations and
// client-side RSC navigations; not prefetches) for the "last visited" landing.
function trackLastPage(request: NextRequest, response: NextResponse, event: NextFetchEvent): NextResponse {
  const { pathname, search } = request.nextUrl
  if (request.method !== "GET" || request.headers.has("next-router-prefetch")) return response
  // Only page views: images, fonts and fetches (sec-fetch-dest image/empty/...) must not become the "last page".
  if (request.headers.get("sec-fetch-dest") !== "document" && !request.headers.has("rsc")) return response
  if (UNTRACKED_PATHS.has(pathname)) return response
  const page = pathname + search
  if (request.cookies.get(LAST_PAGE_COOKIE)?.value === page) return response

  const cookieOptions = {
    path: "/",
    maxAge: LAST_PAGE_MAX_AGE,
    sameSite: "lax" as const,
    httpOnly: true,
    secure: request.nextUrl.protocol === "https:",
  }
  response.cookies.set(LAST_PAGE_COOKIE, page, cookieOptions)

  const lastSync = Number(request.cookies.get(LAST_PAGE_SYNC_COOKIE)?.value ?? 0)
  const now = Date.now()
  if (now - lastSync >= LAST_PAGE_SYNC_INTERVAL_MS) {
    response.cookies.set(LAST_PAGE_SYNC_COOKIE, String(now), cookieOptions)
    syncLastPage(request, page, event)
  }
  return response
}

// Appends the backend's raw Set-Cookie headers. Must run after every
// response.cookies.set() on the same response: NextResponse.cookies rebuilds
// the whole Set-Cookie list from its own map on each set(), silently dropping
// headers appended before it. Appending the refreshed auth cookies before
// trackLastPage() set the last-page cookie lost the rotated refresh_token, so
// the browser kept replaying the old one until reuse detection revoked the
// session.
function appendSetCookies(response: NextResponse, setCookies: string[]): NextResponse {
  for (const raw of setCookies) response.headers.append("Set-Cookie", raw)
  return response
}

const REFRESH_ATTEMPTS = 4
const REFRESH_RETRY_DELAY_MS = 1500

// POSTs /api/auth/refresh, retrying only on a network error or 5xx: a backend
// restart (dev live-reload, rolling deploy) takes a few seconds, and treating
// that as a rejected session logs the user out. A 2xx/4xx is returned as-is,
// since a 401 is the backend's real "session is dead" answer. Throws after the
// last attempt fails.
async function refreshWithRetry(
  backendUrl: string,
  refreshToken: string,
  csrfToken: string | undefined,
  forwardedFor: string | null,
): Promise<Response> {
  let lastError: unknown = new Error("refresh failed")
  for (let attempt = 0; attempt < REFRESH_ATTEMPTS; attempt++) {
    if (attempt > 0) await new Promise((resolve) => setTimeout(resolve, REFRESH_RETRY_DELAY_MS))
    try {
      const res = await fetch(`${backendUrl}/api/auth/refresh`, {
        method: "POST",
        headers: {
          // eslint-disable-next-line no-restricted-syntax -- Proxy runs before Server Components render; lib/server/api.ts is server-only (next/headers-backed) and can't be imported here. Both cookies are needed: refresh_token authenticates the rotation, csrf_token satisfies the CSRF guard now applied to /api/auth/refresh.
          Cookie: `refresh_token=${refreshToken}; csrf_token=${csrfToken ?? ""}`,
          "X-CSRF-Token": csrfToken ?? "",
          // Preserve the browser's address so the backend's auth rate limiter
          // does not bucket every user behind this server's own IP.
          ...(forwardedFor ? { "X-Forwarded-For": forwardedFor } : {}),
        },
        cache: "no-store",
        // Bound each attempt: an unbounded fetch blocks every navigation with
        // nothing on screen (no loading.tsx fires for a redirect).
        signal: AbortSignal.timeout(5000),
      })
      if (res.status < 500) return res
      lastError = new Error(`refresh returned ${res.status}`)
    } catch (err) {
      lastError = err
    }
  }
  throw lastError
}

async function authProxy(request: NextRequest, event: NextFetchEvent): Promise<NextResponse> {
  const { pathname } = request.nextUrl

  const accessToken  = request.cookies.get("access_token")?.value
  const refreshToken = request.cookies.get("refresh_token")?.value
  const csrfToken    = request.cookies.get("csrf_token")?.value

  if (COURSE_LEARN_PATH.test(pathname) && !accessToken && !refreshToken) return NextResponse.next({ request })
  if (isPublicViewRoute(pathname) && !accessToken && !refreshToken) {
    // Tells the layout (AdaptiveShell) to use the slim public shell. Only a hint: the shell also requires no
    // signed-in user, and a forged header only changes the sender's own page.
    request.headers.set(GUEST_SHELL_HEADER, "1")
    return NextResponse.next({ request })
  }
  const sessionStale = !accessToken || jwtExpired(accessToken)
  // Sign-in entry pages redirect a signed-in user to the app, which needs a live access token: with only the
  // refresh token left they must refresh here too, or the page sees a 401 and shows a signed-out view.
  const isEntryPage = SIGNED_IN_REDIRECT_PATHS.has(pathname)
  if (isPublicPath(pathname) && !(isEntryPage && refreshToken && sessionStale)) return NextResponse.next({ request })

  // Token present and not expired — let through immediately.
  if (!sessionStale) return trackLastPage(request, NextResponse.next({ request }), event)

  // No refresh token — redirect to login.
  if (!refreshToken) {
    return loginRedirect(request)
  }

  // Access token missing or expired — attempt a silent refresh.
  const backendUrl = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL
  if (!backendUrl) {
    // Misconfiguration must not open the gate. Letting the request through
    // rendered a protected page for a caller whose session could not be
    // established — the server components behind it re-check, but this gate
    // should not be the thing relying on that.
    return isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)
  }

  try {
    const refreshRes = await refreshWithRetry(backendUrl, refreshToken, csrfToken, request.headers.get("x-forwarded-for"))

    if (!refreshRes.ok) {
      // Forward the backend's cookie clearing (sent on reuse detection) so the
      // browser drops the dead refresh token instead of replaying it on every
      // later navigation. An entry page is public: show it signed out.
      const denied = isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)
      return appendSetCookies(denied, refreshRes.headers.getSetCookie())
    }

    // Refresh succeeded. Forward the new cookies into *this* request instead
    // of redirecting: request.cookies.set() rewrites the Cookie header that
    // NextResponse.next({ request }) forwards downstream, so the Server
    // Components rendering this same response already see the fresh
    // access_token via cookies() — no second navigation round trip. The
    // browser still gets the real Set-Cookie headers (with their original
    // attributes) so subsequent requests carry the refreshed token too.
    const setCookies = refreshRes.headers.getSetCookie()
    for (const raw of setCookies) {
      const pair = raw.split(";", 1)[0]
      const eq = pair.indexOf("=")
      if (eq === -1) continue
      request.cookies.set(pair.slice(0, eq), pair.slice(eq + 1))
    }

    return appendSetCookies(trackLastPage(request, NextResponse.next({ request }), event), setCookies)
  } catch {
    // Backend unreachable (restart, rolling deploy, dropped tunnel) after the
    // retries. The session is intact, so do not send the user to /login, which
    // reads as a logout and drops their page; fail closed with a retryable 503.
    // The gate still never opens: no refreshed session, no protected page.
    if (isEntryPage) return NextResponse.next({ request })
    return new NextResponse("Service temporarily unavailable. Retry in a moment.", {
      status: 503,
      headers: { "Retry-After": "2", "Cache-Control": "no-store" },
    })
  }
}

// Per-request nonce CSP: the policy goes on the request (Next.js reads the nonce
// from it and stamps its own scripts) and on the response (the browser enforces it).
export async function proxy(request: NextRequest, event: NextFetchEvent): Promise<NextResponse> {
  const csp = buildCsp(generateNonce())
  request.headers.set("Content-Security-Policy", csp)
  const response = await authProxy(request, event)
  response.headers.set("Content-Security-Policy", csp)
  // Next marks every dynamic page and its RSC payload `no-store`, which stops the browser restoring the page from the back/forward cache.
  // The HTML is per-user and private either way; `no-cache` still revalidates on a normal visit. Next keeps a Cache-Control that is already set.
  if (isPageRequest(request) && !response.headers.has("Cache-Control")) response.headers.set("Cache-Control", "private, no-cache")
  return response
}

// A browser navigation to a page or the RSC fetch Next makes for one (navigation, prefetch); not an API call or asset.
// Both come back `no-store` otherwise, and a `no-store` fetch response also disables the back/forward cache.
function isPageRequest(request: NextRequest): boolean {
  return request.method === "GET" && (request.headers.get("sec-fetch-dest") === "document" || request.headers.has("rsc"))
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|icons|icon.png|email-logo.png|apple-icon|monaco-vs|manifest.webmanifest|robots.txt|sitemap.xml|llms.txt|opengraph-image|twitter-image|landing/).*)"],
}
