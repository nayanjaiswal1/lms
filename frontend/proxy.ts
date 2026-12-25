import { NextResponse } from "next/server"
import type { NextFetchEvent, NextRequest } from "next/server"
import { LAST_PAGE_COOKIE, LAST_PAGE_SYNC_COOKIE, LAST_PAGE_SYNC_INTERVAL_MS, SIGNED_IN_REDIRECT_PATHS } from "@/lib/constants"
import ROUTES from "@/lib/routes"
import { GUEST_SHELL_HEADER, REQUEST_PATH_HEADER } from "@/lib/constants"
import { isPublicViewRoute } from "@/lib/public-view"
import { isKnownAppPath } from "@/lib/known-routes"
import { buildCsp, generateNonce } from "@/lib/csp"
import { forwardedClientHeaders } from "@/lib/forwarded-client"

const UNTRACKED_PATHS = new Set<string>([ROUTES.LAST_VISITED, ROUTES.LAST_VISITED_RESET, ROUTES.ONBOARDING, ROUTES.ORG_SELECT])
const LAST_PAGE_MAX_AGE = 60 * 60 * 24 * 365

const PUBLIC_EXACT_PATHS = new Set([
  "/",
  "/org",
  "/login",
  "/login/mfa",
  "/login/sso",
  "/register",
  "/forgot-password",
  ROUTES.RESET_PASSWORD,
  "/verify-email",
  ROUTES.LAST_VISITED_RESET,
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
  "/agent-setup.md",
])

const PUBLIC_PREFIXES = [
  ROUTES.AUTH_CALLBACK,
  "/demo/tour/",
  "/calendar/invite/",
  "/certificates/",
  "/hire/",
  "/join/",
  "/showcase/",
  "/r/",
  "/api/",
]

const COURSE_LEARN_PATH = /^\/courses\/[^/]+\/learn(\/.*)?$/

function isPublicPath(pathname: string): boolean {
  if (PUBLIC_EXACT_PATHS.has(pathname)) return true
  return PUBLIC_PREFIXES.some((p) => pathname.startsWith(p))
}

function jwtExpired(token: string): boolean {
  try {
    const parts = token.split(".")
    if (parts.length !== 3) return true
    const pad = parts[1].length % 4
    const b64 = parts[1].replace(/-/g, "+").replace(/_/g, "/") + "=".repeat(pad ? 4 - pad : 0)
    const payload = JSON.parse(atob(b64)) as { exp?: number }
    if (!payload.exp) return true
    return Date.now() / 1000 >= payload.exp - 15
  } catch {
    return true
  }
}

function loginRedirect(request: NextRequest): NextResponse {
  const next = request.nextUrl.pathname + request.nextUrl.search
  const url = request.nextUrl.clone()
  url.pathname = "/login"
  url.search = ""
  url.searchParams.set("next", next)
  return NextResponse.redirect(url)
}

function guestView(request: NextRequest): NextResponse {
  request.cookies.delete("access_token")
  request.cookies.delete("refresh_token")
  request.headers.set(GUEST_SHELL_HEADER, "1")
  return NextResponse.next({ request })
}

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

function trackLastPage(request: NextRequest, response: NextResponse, event: NextFetchEvent): NextResponse {
  const { pathname, search } = request.nextUrl
  if (request.method !== "GET" || request.headers.has("next-router-prefetch")) return response
  if (request.headers.get("sec-fetch-dest") !== "document" && !request.headers.has("rsc")) return response
  if (UNTRACKED_PATHS.has(pathname) || SIGNED_IN_REDIRECT_PATHS.has(pathname) || !isKnownAppPath(pathname)) return response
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

function appendSetCookies(response: NextResponse, setCookies: string[]): NextResponse {
  for (const raw of setCookies) response.headers.append("Set-Cookie", raw)
  return response
}

const REFRESH_ATTEMPTS = 4
const REFRESH_RETRY_DELAY_MS = 1500

async function refreshWithRetry(
  backendUrl: string,
  refreshToken: string,
  csrfToken: string | undefined,
  clientHeaders: Record<string, string>,
  attempts: number,
): Promise<Response> {
  let lastError: unknown = new Error("refresh failed")
  for (let attempt = 0; attempt < attempts; attempt++) {
    if (attempt > 0) await new Promise((resolve) => setTimeout(resolve, REFRESH_RETRY_DELAY_MS))
    try {
      const res = await fetch(`${backendUrl}/api/auth/refresh`, {
        method: "POST",
        headers: {
          // eslint-disable-next-line no-restricted-syntax -- Proxy runs before Server Components render; lib/server/api.ts is server-only (next/headers-backed) and can't be imported here. Both cookies are needed: refresh_token authenticates the rotation, csrf_token satisfies the CSRF guard now applied to /api/auth/refresh.
          Cookie: `refresh_token=${refreshToken}; csrf_token=${csrfToken ?? ""}`,
          "X-CSRF-Token": csrfToken ?? "",
          ...clientHeaders,
        },
        cache: "no-store",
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
    request.headers.set(GUEST_SHELL_HEADER, "1")
    return NextResponse.next({ request })
  }
  const sessionStale = !accessToken || jwtExpired(accessToken)
  const isEntryPage = SIGNED_IN_REDIRECT_PATHS.has(pathname)
  if (isPublicPath(pathname) && !(isEntryPage && refreshToken && sessionStale)) return NextResponse.next({ request })

  if (!sessionStale) return trackLastPage(request, NextResponse.next({ request }), event)

  if (!refreshToken) {
    if (isPublicViewRoute(pathname)) return guestView(request)
    return isKnownAppPath(pathname) ? loginRedirect(request) : NextResponse.next({ request })
  }

  const backendUrl = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL
  if (!backendUrl) {
    return isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)
  }

  try {
    const refreshRes = await refreshWithRetry(backendUrl, refreshToken, csrfToken, forwardedClientHeaders((name) => request.headers.get(name)), isEntryPage ? 1 : REFRESH_ATTEMPTS)

    if (!refreshRes.ok) {
      const denied = isPublicViewRoute(pathname) ? guestView(request) : isEntryPage ? NextResponse.next({ request }) : loginRedirect(request)
      return appendSetCookies(denied, refreshRes.headers.getSetCookie())
    }

    const setCookies = refreshRes.headers.getSetCookie()
    for (const raw of setCookies) {
      const pair = raw.split(";", 1)[0]
      const eq = pair.indexOf("=")
      if (eq === -1) continue
      request.cookies.set(pair.slice(0, eq), pair.slice(eq + 1))
    }

    return appendSetCookies(trackLastPage(request, NextResponse.next({ request }), event), setCookies)
  } catch {
    if (isEntryPage) return NextResponse.next({ request })
    return new NextResponse("Service temporarily unavailable. Retry in a moment.", {
      status: 503,
      headers: { "Retry-After": "2", "Cache-Control": "no-store" },
    })
  }
}

export async function proxy(request: NextRequest, event: NextFetchEvent): Promise<NextResponse> {
  const csp = buildCsp(generateNonce())
  request.headers.set("Content-Security-Policy", csp)
  request.headers.set(REQUEST_PATH_HEADER, request.nextUrl.pathname + request.nextUrl.search)
  const response = await authProxy(request, event)
  response.headers.set("Content-Security-Policy", csp)
  if (isPageRequest(request) && !response.headers.has("Cache-Control")) response.headers.set("Cache-Control", "private, no-cache, no-transform")
  return response
}

function isPageRequest(request: NextRequest): boolean {
  return request.method === "GET" && (request.headers.get("sec-fetch-dest") === "document" || request.headers.has("rsc"))
}

export const config = {
  matcher: ["/((?!healthz$|_next/static|_next/image|favicon.ico|icons|icon.png|email-logo.png|apple-icon|monaco-vs|manifest.webmanifest|robots.txt|sw.js$|sitemap.xml|llms.txt|opengraph-image|twitter-image|landing/|course-covers/|course-media/).*)"],
}
