"use server";

import { revalidatePath } from "next/cache";

import type { Page } from "@/lib/pagination";
import type { EmailSuppression, PlatformEmail } from "@/lib/platform-email";
import ROUTES from "@/lib/routes";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";

const BASE = "/api/admin/platform/email";

function refresh() {
  revalidatePath(ROUTES.PLATFORM_EMAIL);
  revalidatePath(ROUTES.PLATFORM_EMAIL_SUPPRESSIONS);
}

/** Next page of the delivery log under the same filters (infinite scroll). */
export async function loadMoreEmailLogAction(query: string, cursor: string): Promise<ActionResult<Page<PlatformEmail>>> {
  return apiActionPage<PlatformEmail>(`${BASE}/log${query ? `?${query}` : ""}`, cursor);
}

/** Next page of the suppression list under the same search (infinite scroll). */
export async function loadMoreSuppressionsAction(
  query: string,
  cursor: string,
): Promise<ActionResult<Page<EmailSuppression>>> {
  return apiActionPage<EmailSuppression>(`${BASE}/suppressions${query ? `?${query}` : ""}`, cursor);
}

/** Re-queues the send of a failed email. */
export async function resendEmailAction(id: string): Promise<ActionResult> {
  const result = await apiAction("POST", `${BASE}/log/${id}/resend`);
  if (!result.error) refresh();
  return result;
}

/** Blocks an address for every tenant. */
export async function addSuppressionAction(email: string): Promise<ActionResult> {
  const result = await apiAction("POST", `${BASE}/suppressions`, { email: email.trim() });
  if (!result.error) refresh();
  return result;
}

/** Lifts a block, whatever put it there. */
export async function removeSuppressionAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `${BASE}/suppressions/${id}`);
  if (!result.error) refresh();
  return result;
}
