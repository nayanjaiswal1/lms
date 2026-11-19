"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";

export interface StaffCandidate {
  id: string;
  name: string;
  email: string;
  platform_role: string;
}

/** Exact-email lookup of the account to appoint. Owner-only on the backend. */
export async function lookupStaffCandidateAction(email: string): Promise<ActionResult<StaffCandidate>> {
  return apiAction<StaffCandidate>("GET", `/api/admin/platform/staff/lookup?email=${encodeURIComponent(email)}`);
}

/** Promote ("platform_admin") or demote ("user") an existing account. Owner-only on the backend. */
export async function setPlatformStaffRoleAction(userId: string, role: "platform_admin" | "user"): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/platform/staff/${encodeURIComponent(userId)}`, { role });
  if (result.ok) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}
