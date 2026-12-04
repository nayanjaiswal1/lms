import "server-only";

import { forwardSetCookies } from "@/lib/server/set-cookie";
import { resolveLegalGateRedirect } from "@/lib/server/legal";
import { authFetchWithCookies } from "@/lib/server/auth-fetch";
import ROUTES from "@/lib/routes";

export function getField(source: unknown, key: string): unknown {
  return source && typeof source === "object"
    ? (source as Record<string, unknown>)[key]
    : undefined;
}

export function asString(value: unknown): string | undefined {
  return typeof value === "string" && value.length > 0 ? value : undefined;
}

function orgCount(body: unknown): number {
  const orgs = getField(getField(body, "data"), "orgs");
  return Array.isArray(orgs) ? orgs.length : 0;
}

export async function resolveLoginDestination(
  apiUrl: string,
  response: Response,
  body: unknown,
  next: string | null,
): Promise<string> {
  await forwardSetCookies(response.headers);

  const legalRedirect = await resolveLegalGateRedirect(apiUrl, response.headers, next);
  if (legalRedirect) return legalRedirect;

  const onboardingCompleted = getField(getField(body, "data"), "onboarding_completed");
  if (onboardingCompleted === false) {
    return ROUTES.ONBOARDING;
  }

  const count = orgCount(body);
  if (count > 1) {
    return ROUTES.ORG_SELECT;
  }

  if (count === 1) {
    const orgs = getField(getField(body, "data"), "orgs");
    const orgId = asString(getField(Array.isArray(orgs) ? orgs[0] : undefined, "id"));
    if (orgId) {
      const accessCookie = accessCookieOf(response);
      const switchRes = await authFetchWithCookies(
        "/api/orgs/switch",
        { org_id: orgId },
        // eslint-disable-next-line no-restricted-syntax -- see comment above; raw token forward required for forwardSetCookies.
        { headers: accessCookie ? { Cookie: accessCookie } : {} },
      ).catch(() => null);
      void switchRes;
    }
  }

  return next ?? (await landingPage(apiUrl, accessCookieOf(response))) ?? ROUTES.HOME;
}

function accessCookieOf(response: Response): string {
  return response.headers.getSetCookie?.().filter((c) => c.startsWith("access_token=")).join("; ") ?? "";
}

async function landingPage(apiUrl: string, accessCookie: string): Promise<string | null> {
  if (!accessCookie) return null;
  try {
    const res = await fetch(`${apiUrl}/api/auth/me`, {
      // eslint-disable-next-line no-restricted-syntax -- the token this response set is not in the cookie store yet.
      headers: { Cookie: accessCookie },
      cache: "no-store",
    });
    if (!res.ok) return null;
    const user = getField(getField(await res.json(), "data"), "user");
    return asString(getField(user, "default_landing_page")) ?? ROUTES.DASHBOARD;
  } catch {
    return null;
  }
}
