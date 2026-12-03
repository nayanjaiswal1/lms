"use server";

import { revalidatePath } from "next/cache";

import type { Page } from "@/lib/pagination";
import type { PlatformPaymentEvent, PlatformPurchase, RefundResult, ReplayResult } from "@/lib/platform-payments";
import ROUTES from "@/lib/routes";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";

const BASE = "/api/admin/platform/payments";

/** Next page of the purchase list under the same filters (infinite scroll). */
export async function loadMorePlatformPurchasesAction(
  query: string,
  cursor: string,
): Promise<ActionResult<Page<PlatformPurchase>>> {
  return apiActionPage<PlatformPurchase>(`${BASE}/purchases${query ? `?${query}` : ""}`, cursor);
}

/** Next page of the gateway-event list under the same filter (infinite scroll). */
export async function loadMorePlatformEventsAction(
  query: string,
  cursor: string,
): Promise<ActionResult<Page<PlatformPaymentEvent>>> {
  return apiActionPage<PlatformPaymentEvent>(`${BASE}/events${query ? `?${query}` : ""}`, cursor);
}

function refresh(purchaseId?: string) {
  revalidatePath(ROUTES.PLATFORM_PAYMENTS);
  revalidatePath(ROUTES.PLATFORM_PAYMENTS_WEBHOOKS);
  revalidatePath(ROUTES.PLATFORM_PAYMENTS_REVENUE);
  if (purchaseId) revalidatePath(ROUTES.platformPurchase(purchaseId));
}

/** Reverses a paid purchase through the gateway and revokes what it granted. Safe to repeat. */
export async function refundPurchaseAction(purchaseId: string, reason: string): Promise<ActionResult> {
  const result = await apiAction<RefundResult>("POST", `${BASE}/purchases/${purchaseId}/refund`, { reason: reason.trim() });
  if (result.error) return { error: result.error };
  refresh(purchaseId);
  return { ok: true };
}

/** Re-runs a failed or unfinished gateway event from its stored payload. */
export async function replayEventAction(eventId: string, purchaseId?: string): Promise<ActionResult<ReplayResult>> {
  const result = await apiAction<ReplayResult>("POST", `${BASE}/events/${eventId}/replay`);
  if (!result.error) refresh(purchaseId);
  return result;
}
