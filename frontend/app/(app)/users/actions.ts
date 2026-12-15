"use server";

import { revalidatePath } from "next/cache";
import { captchaBypassHeaders } from "@/lib/server/captcha";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { BatchInviteResult } from "@/lib/orgs/types";

export interface MemberActionState {
  error?: string;
}

export async function updateUserStatusAction(
  orgId: string,
  memberId: string,
  status: "active" | "suspended",
): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/orgs/${orgId}/members/${memberId}`, { status });
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}

export async function setMemberTitleAction(
  orgId: string,
  memberId: string,
  title: string,
): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/orgs/${orgId}/members/${memberId}`, { title });
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}

export async function removeUserAction(orgId: string, memberId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/orgs/${orgId}/members/${memberId}`);
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}

export async function bulkUpdateUserStatusAction(
  orgId: string,
  memberIds: string[],
  status: "active" | "suspended",
): Promise<ActionResult<{ failed: number }>> {
  const results = await Promise.all(
    memberIds.map((memberId) => apiAction("PATCH", `/api/orgs/${orgId}/members/${memberId}`, { status })),
  );
  const failed = results.filter((r) => !r.ok).length;
  if (failed < results.length) revalidatePath(ROUTES.USERS);
  if (failed > 0) return { error: `${failed} of ${memberIds.length} update(s) failed.`, data: { failed } };
  return { ok: true, data: { failed: 0 } };
}

export async function bulkRemoveUsersAction(
  orgId: string,
  memberIds: string[],
): Promise<ActionResult<{ failed: number }>> {
  const results = await Promise.all(
    memberIds.map((memberId) => apiAction("DELETE", `/api/orgs/${orgId}/members/${memberId}`)),
  );
  const failed = results.filter((r) => !r.ok).length;
  if (failed < results.length) revalidatePath(ROUTES.USERS);
  if (failed > 0) return { error: `${failed} of ${memberIds.length} removal(s) failed.`, data: { failed } };
  return { ok: true, data: { failed: 0 } };
}

export async function setAccountStatusAction(
  userId: string,
  status: "active" | "suspended" | "deactivated",
  reason?: string,
): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/admin/rbac/users/${userId}/status`, {
    status,
    reason: reason ?? "",
  });
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}

export async function resetUserPasswordAction(email: string): Promise<ActionResult> {
  return apiAction("POST", "/api/auth/forgot-password", { email }, captchaBypassHeaders());
}

export async function revokeInviteAction(
  prev: MemberActionState,
  formData: FormData,
): Promise<MemberActionState> {
  const orgId = formData.get("org_id") as string | null;
  const inviteId = formData.get("invite_id") as string | null;

  if (!orgId || !inviteId) return { error: "Missing required fields." };

  const result = await apiAction("DELETE", `/api/orgs/${orgId}/invites/${inviteId}`);
  if (!result.ok) {
    return { error: result.error ?? "Failed to revoke invite." };
  }

  revalidatePath(ROUTES.USERS);
  return {};
}

export async function resendInviteAction(orgId: string, inviteId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/orgs/${orgId}/invites/${inviteId}/resend`);
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}

export async function bulkCreateInvitesAction(
  orgId: string,
  emails: string[],
  role: string,
): Promise<ActionResult<BatchInviteResult>> {
  const result = await apiAction<BatchInviteResult>("POST", `/api/orgs/${orgId}/invites/batch`, { emails, role });
  if (result.ok) revalidatePath(ROUTES.USERS);
  return result;
}
