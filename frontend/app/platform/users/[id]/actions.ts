"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

const base = (userId: string) => `/api/admin/platform/users/${userId}`;

async function run(userId: string, method: "POST" | "DELETE", path: string, body?: unknown): Promise<ActionResult> {
  const result = await apiAction(method, `${base(userId)}${path}`, body);
  if (!result.error) revalidatePath(ROUTES.platformUser(userId));
  return result;
}

/** Suspends or restores the account in every org; a suspension signs the user out at once. */
export async function setUserStatusAction(
  userId: string,
  status: "active" | "suspended",
  reason: string,
): Promise<ActionResult> {
  return run(userId, "POST", "/status", { status, reason: reason.trim() });
}

/** Removes the authenticator app and recovery codes so the user can set 2FA up again. */
export async function resetUserMfaAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/mfa/reset");
}

/** Signs the user out on every device. */
export async function revokeUserSessionsAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/sessions/revoke");
}

/** Emails the user a fresh verification link. */
export async function resendUserVerificationAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/resend-verification");
}

/** Removes one passkey. */
export async function removeUserPasskeyAction(userId: string, passkeyId: string): Promise<ActionResult> {
  return run(userId, "DELETE", `/passkeys/${passkeyId}`);
}
