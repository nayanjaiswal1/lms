"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

async function run(orgId: string, path: string, body?: unknown): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/admin/platform/orgs/${orgId}${path}`, body);
  if (!result.error) {
    revalidatePath(ROUTES.platformOrg(orgId));
    revalidatePath(ROUTES.PLATFORM_ORGS);
  }
  return result;
}

/** Blocks every member of the org; nothing is deleted. */
export async function suspendOrgAction(orgId: string, reason: string): Promise<ActionResult> {
  return run(orgId, "/suspend", { reason: reason.trim() });
}

/** Lifts a suspension, or cancels a pending deletion. */
export async function restoreOrgAction(orgId: string): Promise<ActionResult> {
  return run(orgId, "/restore");
}

/** Archives the org and starts the grace period; it stays restorable until then. */
export async function deleteOrgAction(orgId: string, reason: string): Promise<ActionResult> {
  return run(orgId, "/delete", { reason: reason.trim() });
}

/** Makes the member the org's owner; the previous owners become admins. */
export async function transferOrgOwnershipAction(orgId: string, userId: string): Promise<ActionResult> {
  return run(orgId, "/transfer-ownership", { user_id: userId });
}
