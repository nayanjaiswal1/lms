import "server-only";
import { cookies, headers } from "next/headers";
import { notFound, redirect, unstable_rethrow } from "next/navigation";
import { cache } from "react";
import ROUTES from "@/lib/routes";
import { entriesToPage, withCursor, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import { forwardSetCookies } from "@/lib/server/set-cookie";

export interface ActionResult<T = undefined> {
  ok?: boolean;
  data?: T;
  error?: string;
  fieldErrors?: Record<string, string>;
  conflict?: T;
  status?: number;
  code?: string;
  retryAfter?: number;
}

export async function clientIpHeaders(): Promise<Record<string, string>> {
  try {
    const h = await headers();
    const trustedHeader = process.env.TRUSTED_CLIENT_IP_HEADER?.toLowerCase();
    const forwarded = (trustedHeader && h.get(trustedHeader)) || h.get("x-forwarded-for") || h.get("x-real-ip");
    const userAgent = h.get("user-agent");
    return {
      ...(forwarded && { "X-Forwarded-For": forwarded }),
      ...(userAgent && { "User-Agent": userAgent }),
    };
  } catch {
    return {};
  }
}

export function baseURL(): string {
  const url = process.env.BACKEND_URL ?? process.env.NEXT_PUBLIC_API_URL;
  if (!url) throw new Error("BACKEND_URL is not configured");
  return url;
}

export async function authHeaders(): Promise<Record<string, string>> {
  const store = await cookies();
  const accessToken = store.get("access_token")?.value ?? "";
  const csrfToken = store.get("csrf_token")?.value ?? "";
  const deviceId = store.get("device_id")?.value;
  const viewAs = store.get("view_as")?.value;
  return {
    "Content-Type": "application/json",
    // eslint-disable-next-line no-restricted-syntax -- this is the one place allowed to build the Cookie header; everyone else must call authHeaders()/apiGet/apiAction.
    Cookie: `access_token=${accessToken}; csrf_token=${csrfToken}${deviceId ? `; device_id=${deviceId}` : ""}${viewAs ? `; view_as=${viewAs}` : ""}`,
    "X-CSRF-Token": csrfToken,
    ...(await clientIpHeaders()),
  };
}

export const apiGet = cache(<T,>(path: string) => fetchData<T>("GET", path)) as <T>(path: string) => Promise<T>;

export function apiGetPage<T>(path: string, cursor?: string): Promise<Page<T>> {
  return apiGet<Page<T>>(withCursor(path, cursor));
}

export function apiPost<T>(path: string, payload?: unknown): Promise<T> {
  return fetchData<T>("POST", path, payload);
}

export class BackendUnavailableError extends Error {
  constructor(detail: string) {
    super(`Backend unavailable: ${detail}`);
    this.name = "BackendUnavailableError";
  }
}

const UNAVAILABLE_STATUSES = new Set([502, 503, 504]);

export function nullIfMissing(err: unknown): null {
  unstable_rethrow(err);
  if (err instanceof BackendUnavailableError) throw err;
  return null;
}

async function fetchData<T>(method: "GET" | "POST", path: string, payload?: unknown): Promise<T> {
  const headers = await authHeaders();
  const init: RequestInit =
    method === "GET"
      ? { method, headers, cache: "no-store" }
      : { method, headers, body: jsonBody(payload), cache: "no-store" };
  const res = await fetch(`${baseURL()}${path}`, init).catch((err: unknown) => {
    throw new BackendUnavailableError(`${method} ${path}: ${err instanceof Error ? err.message : "network error"}`);
  });
  if (UNAVAILABLE_STATUSES.has(res.status)) throw new BackendUnavailableError(`${method} ${path}: ${res.status}`);
  if (res.status === 401) redirect("/login");
  if (res.status === 403 && method === "GET") {
    const body = await res.clone().json().catch(() => ({})) as { error?: string; code?: string };
    if (body.code === "org_mfa_required") redirect(ROUTES.SETTINGS_SECURITY);
    if (body.code === "org_ip_blocked") throw new Error(body.error ?? "Access from this network is not allowed.");
    notFound();
  }
  await assertOk(res, method, path);
  const body = await res.json() as { data: T };
  return body.data;
}

async function assertOk(res: Response, method: string, path: string): Promise<void> {
  if (res.status === 429) throw new Error(tooManyRequests(res, "and refresh."));
  if (!res.ok) {
    const body = await res.json().catch(() => ({})) as { error?: string };
    throw new Error(body.error ?? `${method} ${path} failed: ${res.status}`);
  }
}

export function jsonBody(payload: unknown): string | undefined {
  return payload !== undefined ? JSON.stringify(payload) : undefined;
}

export function tryBaseURL(): string | null {
  try {
    return baseURL();
  } catch {
    return null;
  }
}

function tooManyRequests(res: Response, tail: "and refresh." | "before trying again."): string {
  const wait = retryAfterSeconds(res);
  return `Too many requests. Please wait ${wait} second${wait === 1 ? "" : "s"} ${tail}`;
}

interface ErrorEnvelope<T> {
  data?: T;
  error?: string;
  code?: string;
  fields?: Record<string, string>;
}

export function actionErrorMessage(json: { error?: string; fields?: Record<string, string> }, fallback: string): string {
  if (json.error && json.error !== "validation failed") return json.error;
  const firstFieldMessage = json.fields ? Object.values(json.fields)[0] : undefined;
  return firstFieldMessage ?? json.error ?? fallback;
}

export async function apiGetPublic<T>(
  path: string,
  opts?: { revalidate?: number; headers?: Record<string, string> },
): Promise<T> {
  const revalidate = opts?.revalidate ?? 60;
  const res = await fetch(`${baseURL()}${path}`, {
    headers: opts?.headers,
    next: { revalidate },
  });
  await assertOk(res, "GET", path);
  const body = await res.json() as { data: T };
  return body.data;
}

export async function apiUpload<T = undefined>(
  path: string,
  formData: FormData,
): Promise<ActionResult<T>> {
  const url = tryBaseURL();
  if (!url) return { error: "Service unavailable." };
  try {
    const { "Content-Type": _contentType, ...headers } = await authHeaders();
    const res = await fetch(`${url}${path}`, {
      method:  "POST",
      headers,
      body:  formData,
      cache: "no-store",
    });
    return await actionResponse<T>(res, "Upload failed.");
  } catch {
    return { error: "Upload failed. Please try again." };
  }
}

export async function apiActionPublic<T = undefined>(
  method: string,
  path: string,
  payload?: unknown,
  extraHeaders?: Record<string, string>,
): Promise<ActionResult<T>> {
  const url = tryBaseURL();
  if (!url) return { error: "Service unavailable." };
  try {
    const res = await fetch(`${url}${path}`, {
      method,
      headers: { "Content-Type": "application/json", ...extraHeaders, ...(await clientIpHeaders()) },
      body: jsonBody(payload),
      cache: "no-store",
    });
    return await actionResponse<T>(res, "Request failed.");
  } catch {
    return { error: "Network error. Please try again." };
  }
}

export function idempotencyHeader(key: string): Record<string, string> {
  return { "Idempotency-Key": key };
}

export async function apiAction<T = undefined>(
  method: string,
  path: string,
  payload?: unknown,
  extraHeaders?: Record<string, string>,
): Promise<ActionResult<T>> {
  const url = tryBaseURL();
  if (!url) return { error: "Service unavailable." };
  try {
    const res = await fetch(`${url}${path}`, {
      method,
      headers: { ...(await authHeaders()), ...extraHeaders },
      body: jsonBody(payload),
      cache: "no-store",
    });
    const json = await res.json().catch(() => ({})) as ErrorEnvelope<T>;
    if (res.status === 429) {
      const generic = !json.code || json.code === "rate_limited";
      return {
        error: generic
          ? tooManyRequests(res, "before trying again.")
          : actionErrorMessage(json, "Too many requests."),
        code: json.code,
        status: 429,
        retryAfter: parseRetryAfter(res),
      };
    }
    if (!res.ok) {
      return {
        error: actionErrorMessage(json, "Request failed."),
        code: json.code,
        fieldErrors: json.fields,
        conflict: res.status === 409 ? json.data : undefined,
        status: res.status,
        retryAfter: parseRetryAfter(res),
      };
    }
    await forwardSetCookies(res.headers).catch(() => undefined);
    return { ok: true, data: json.data };
  } catch {
    return { error: "Network error. Please try again." };
  }
}

async function actionResponse<T>(res: Response, fallback: string): Promise<ActionResult<T>> {
  if (res.status === 429) return { error: tooManyRequests(res, "before trying again.") };
  const json = await res.json().catch(() => ({})) as ErrorEnvelope<T>;
  if (!res.ok) {
    return {
      error: actionErrorMessage(json, fallback),
      code: json.code,
      fieldErrors: json.fields,
      conflict: res.status === 409 ? json.data : undefined,
    };
  }
  return { ok: true, data: json.data };
}

function parseRetryAfter(res: Response): number | undefined {
  const raw = res.headers.get("Retry-After");
  const parsed = raw ? parseInt(raw, 10) : NaN;
  return isNaN(parsed) ? undefined : parsed;
}

function retryAfterSeconds(res: Response): number {
  return parseRetryAfter(res) ?? 60;
}

export function apiActionPage<T>(path: string, cursor: string): Promise<ActionResult<Page<T>>> {
  return apiAction<Page<T>>("GET", withCursor(path, cursor));
}

export async function apiActionEntriesPage<T>(path: string, cursor: string): Promise<ActionResult<Page<T>>> {
  const res = await apiAction<{ entries?: T[]; next_cursor?: string }>("GET", withCursor(path, cursor));
  if (!res.ok || !res.data) return { error: res.error ?? "Couldn't load more.", status: res.status };
  return { ok: true, data: entriesToPage(res.data) };
}
