"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { TierChange } from "@/lib/platform-users";

/** Moves one student onto a different individual pricing tier; the change is logged with the optional reason. */
export async function setUserTierAction(userId: string, reason: string, tierId: string): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/users/${userId}/tier`, {
    tier_id: tierId,
    reason: reason.trim() || undefined,
  });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}

/** Moves many students (max 200) onto one tier in a single transaction. */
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

/** Sets one student's own device limit; null returns them to their plan's. */
export async function setUserSessionLimitAction(userId: string, limit: number | null): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/users/${userId}/session-limit`, { limit });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_USERS);
  return result;
}

/** Latest 20 tier changes for one student. */
export async function getUserTierHistoryAction(userId: string): Promise<ActionResult<{ items: TierChange[] }>> {
  return apiAction<{ items: TierChange[] }>("GET", `/api/admin/users/${userId}/tier-history`);
}
