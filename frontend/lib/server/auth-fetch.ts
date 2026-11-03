import "server-only";

import { cookies } from "next/headers";

import { baseURL, clientIpHeaders, jsonBody } from "@/lib/server/api";
import { forwardSetCookies } from "@/lib/server/set-cookie";

// Shared unauthenticated backend fetch for flows that mint or rotate session
// cookies (login, passkey finish, register, verify-email, demo, org switch,
// org create, calendar-invite accept, OAuth exchange). apiAction/apiGet can't
// be reused here — they only read existing cookies and never capture
// Set-Cookie from the response, so every one of these flows needs the raw
// Response for forwardSetCookies() plus status-code branching the
// ActionResult shape can't express.
//
// Always POSTs JSON with the client-IP headers and forwards any Set-Cookie
// the backend issued (no-op when there is none). Returns the raw Response
// plus the parsed body so callers keep their own error mapping
// (resolveError/getError/actionErrorMessage). Throws on missing config or
// network failure — callers translate those into their own copy.
interface AuthFetchResult {
  response: Response;
  body: unknown;
}

// Sign-in flows need the browser's device_id (so the new session is linked to
// this browser's account list) and any live refresh_token (so the session it
// replaces joins that list too). Both are credentials-free for the backend:
// device_id is only hashed, refresh_token is only looked up.
async function deviceCookieHeader(): Promise<Record<string, string>> {
  const store = await cookies();
  const parts = ["device_id", "refresh_token"].flatMap((name) => {
    const value = store.get(name)?.value;
    return value ? [`${name}=${value}`] : [];
  });
  // eslint-disable-next-line no-restricted-syntax -- pre-session bootstrap: authHeaders() carries no refresh_token, and a sign-in has no access_token yet.
  return parts.length > 0 ? { Cookie: parts.join("; ") } : {};
}

export async function authFetchWithCookies(
  path: string,
  payload?: unknown,
  init?: { method?: string; headers?: Record<string, string> },
): Promise<AuthFetchResult> {
  const res = await fetch(`${baseURL()}${path}`, {
    method: init?.method ?? "POST",
    headers: {
      "Content-Type": "application/json",
      ...(await clientIpHeaders()),
      ...(await deviceCookieHeader()),
      ...init?.headers,
    },
    body: jsonBody(payload),
    cache: "no-store",
  });
  await forwardSetCookies(res.headers).catch(() => undefined);
  const body: unknown = await res.json().catch(() => null);
  return { response: res, body };
}
