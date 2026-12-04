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

export async function suspendOrgAction(orgId: string, reason: string): Promise<ActionResult> {
  return run(orgId, "/suspend", { reason: reason.trim() });
}

export async function restoreOrgAction(orgId: string): Promise<ActionResult> {
  return run(orgId, "/restore");
}

export async function deleteOrgAction(orgId: string, reason: string): Promise<ActionResult> {
  return run(orgId, "/delete", { reason: reason.trim() });
}

export async function transferOrgOwnershipAction(orgId: string, userId: string): Promise<ActionResult> {
  return run(orgId, "/transfer-ownership", { user_id: userId });
}
