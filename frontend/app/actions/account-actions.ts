"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { ACCOUNT_COPY, type DeviceAccountList } from "@/lib/accounts";
import { LAST_PAGE_COOKIE, LAST_PAGE_SYNC_COOKIE } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import { actionErrorMessage, apiAction, authHeaders, baseURL, type ActionResult } from "@/lib/server/api";
import { getField, resolveLoginDestination } from "@/lib/server/login-destination";

interface SwitchResult {
  redirectTo: string;
  name: string;
}

export async function listAccountsAction(): Promise<ActionResult<DeviceAccountList>> {
  return apiAction<DeviceAccountList>("GET", "/api/auth/accounts");
}

// Not apiAction: the switch response sets the new session cookies and the
// destination (onboarding / org select / org auto-switch) comes from its body,
// both handled by resolveLoginDestination, which needs the raw Response.
export async function switchAccountAction(userId: string): Promise<ActionResult<SwitchResult>> {
  let res: Response;
  let body: unknown;
  let apiUrl: string;
  try {
    apiUrl = baseURL();
    res = await fetch(`${apiUrl}/api/auth/accounts/switch`, {
      method: "POST",
      headers: await authHeaders(),
      body: JSON.stringify({ user_id: userId }),
      cache: "no-store",
    });
    body = await res.json().catch(() => null);
  } catch {
    return { error: ACCOUNT_COPY.switchFailed };
  }
  if (!res.ok) {
    return { error: actionErrorMessage((body ?? {}) as { error?: string }, ACCOUNT_COPY.switchFailed) };
  }

  // Per-account landing state must not follow the user into the other account.
  const jar = await cookies();
  jar.delete(LAST_PAGE_COOKIE);
  jar.delete(LAST_PAGE_SYNC_COOKIE);

  const redirectTo = await resolveLoginDestination(apiUrl, res, body, null);
  const name = getField(getField(getField(body, "data"), "user"), "name");
  return { ok: true, data: { redirectTo, name: typeof name === "string" ? name : "" } };
}

interface RemoveResult {
  removed_current: boolean;
}

export async function removeAccountAction(userId: string): Promise<ActionResult<RemoveResult>> {
  const result = await apiAction<RemoveResult>("DELETE", `/api/auth/accounts/${encodeURIComponent(userId)}`);
  if (result.ok && result.data?.removed_current) redirect(ROUTES.LOGIN);
  return result;
}

export async function signOutAllAccountsAction(): Promise<ActionResult> {
  const result = await apiAction("POST", "/api/auth/accounts/signout-all");
  if (!result.ok) return result;
  const jar = await cookies();
  for (const name of ["access_token", "refresh_token", "csrf_token", "device_id"]) jar.delete(name);
  redirect(ROUTES.LOGIN);
}
