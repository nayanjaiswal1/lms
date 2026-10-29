"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";

/** Withdraws the org's own pending request. */
export async function cancelChangeRequestAction(orgId: string, requestId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/orgs/${orgId}/change-requests/${requestId}`);
  if (result.ok) revalidatePath("/org/settings", "layout");
  return result;
}
