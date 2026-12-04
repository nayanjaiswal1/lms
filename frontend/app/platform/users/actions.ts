"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { TierChange } from "@/lib/platform-users";

export async function setUserTierAction(userId: string, reason: string, tierId: string): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/users/${userId}/tier`, {
    tier_id: tierId,
    reason: reason.trim() || undefined,
  });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}

export async function bulkSetUserTierAction(
  userIds: string[],
  reason: string,
  tierId: string,
): Promise<ActionResult<{ updated: number }>> {
  const result = await apiAction<{ updated: number }>("POST", "/api/admin/users/tiers/bulk", {
    user_ids: userIds,
    tier_id: tierId,
    reason: reason.trim() || undefined,
  });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}

export async function setUserSessionLimitAction(userId: string, limit: number | null): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/users/${userId}/session-limit`, { limit });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}

export async function getUserTierHistoryAction(userId: string): Promise<ActionResult<{ items: TierChange[] }>> {
  return apiAction<{ items: TierChange[] }>("GET", `/api/admin/users/${userId}/tier-history`);
}
