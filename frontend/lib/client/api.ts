import { ACCOUNT_MISMATCH_MESSAGE } from "@/lib/accounts"
import { markAccountStale, renderedAccountId } from "@/lib/client/account-sync"

function csrfToken(): string {
  return (
    document.cookie
      .split("; ")
      .find((c) => c.startsWith("csrf_token="))
      ?.slice("csrf_token=".length) ?? ""
  )
}

function headersToRecord(headers: HeadersInit | undefined): Record<string, string> {
  if (headers === undefined) return {};
  if (Array.isArray(headers)) return Object.fromEntries(headers);
  if (headers instanceof Headers) return Object.fromEntries(headers);
  return headers;
}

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
