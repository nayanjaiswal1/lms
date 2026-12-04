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

export async function setUserStatusAction(
  userId: string,
  status: "active" | "suspended",
  reason: string,
): Promise<ActionResult> {
  return run(userId, "POST", "/status", { status, reason: reason.trim() });
}

export async function resetUserMfaAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/mfa/reset");
}

export async function revokeUserSessionsAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/sessions/revoke");
}

export async function resendUserVerificationAction(userId: string): Promise<ActionResult> {
  return run(userId, "POST", "/resend-verification");
}

export async function removeUserPasskeyAction(userId: string, passkeyId: string): Promise<ActionResult> {
  return run(userId, "DELETE", `/passkeys/${passkeyId}`);
}
