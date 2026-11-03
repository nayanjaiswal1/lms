import { ACCOUNT_MISMATCH_MESSAGE } from "@/lib/accounts"
import { markAccountStale, renderedAccountId } from "@/lib/client/account-sync"

// csrf_token is deliberately not httpOnly (double-submit cookie pattern) so
// client components can read and echo it back — see backend RequireCSRF.
export function csrfToken(): string {
  return (
    document.cookie
      .split("; ")
      .find((c) => c.startsWith("csrf_token="))
      ?.slice("csrf_token=".length) ?? ""
  )
}

// Always same-origin (relative /api/...), proxied to the backend by
// next.config.ts's rewrites(). The auth cookie is minted first-party on the
// frontend's own domain (see lib/server/set-cookie.ts), so a client-side
// fetch straight to NEXT_PUBLIC_API_URL is cross-site and never carries it —
// SameSite=Lax silently drops it, producing a 401 with no Cookie header at
// all (see backend/internal/auth/handler.go's cookie config).
function headersToRecord(headers: HeadersInit | undefined): Record<string, string> {
  if (headers === undefined) return {};
  if (Array.isArray(headers)) return Object.fromEntries(headers);
  if (headers instanceof Headers) return Object.fromEntries(headers);
  return headers;
}

// One refresh at a time: parallel 401s share the same request, so the rotating
// refresh token is spent once and the others reuse its result.
let refreshing: Promise<boolean> | null = null

function refreshSession(): Promise<boolean> {
  refreshing ??= fetch("/api/auth/refresh", {
    method: "POST",
    credentials: "include",
    headers: { "X-CSRF-Token": csrfToken() },
  })
    .then((res) => res.ok)
    .catch(() => false)
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

// Tells the backend which account this page was rendered for; it answers 409
// when another tab switched accounts since (see lib/client/account-sync.ts).
function accountHeader(): Record<string, string> {
  const id = renderedAccountId()
  return id ? { "X-Account-Id": id } : {}
}

export async function apiFetch<T>(path: string, options?: RequestInit): Promise<T | null> {
  try {
    const send = () =>
      fetch(`/api${path}`, {
        ...options,
        credentials: "include",
        headers: {
          "Content-Type": "application/json",
          "X-CSRF-Token": csrfToken(),
          ...accountHeader(),
          ...headersToRecord(options?.headers),
        },
      })
    let res = await send()
    if (res.status === 409 && accountHeader()["X-Account-Id"]) {
      const body = (await res.clone().json().catch(() => null)) as { error?: string } | null
      if (body?.error === ACCOUNT_MISMATCH_MESSAGE) {
        markAccountStale({ name: null })
        return null
      }
    }
    if (res.status === 401) {
      // The access token expired mid-page: refresh once and retry. Anonymous
      // viewers get the same null as before when the refresh fails.
      if (!(await refreshSession())) return null
      res = await send()
    }
    if (!res.ok) return null
    if (res.status === 204) return undefined as unknown as T
    const text = await res.text()
    if (!text) return undefined as unknown as T
    const body = JSON.parse(text) as { data: T }
    return body.data ?? (undefined as unknown as T)
  } catch {
    return null
  }
}
