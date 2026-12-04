import "server-only";

import { cookies } from "next/headers";

import { baseURL, clientIpHeaders, jsonBody } from "@/lib/server/api";
import { forwardSetCookies } from "@/lib/server/set-cookie";

interface AuthFetchResult {
  response: Response;
  body: unknown;
}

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
