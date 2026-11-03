"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@/lib/pagination";
import type { AccessRequest, SignupMode } from "@/lib/access-requests";

export async function loadMoreAccessRequestsAction(cursor: string): Promise<ActionResult<Page<AccessRequest>>> {
  return apiActionPage<AccessRequest>("/api/admin/access-requests", cursor);
}

/** Approve queues an ordinary learner invite into the default org; decline just closes the request. */
export async function reviewAccessRequestAction(id: string, decision: "approve" | "decline"): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/admin/access-requests/${id}/${decision}`);
  if (result.ok) revalidatePath(ROUTES.PLATFORM_ACCESS_REQUESTS);
  return result;
}

/** Saves the sign-up mode and/or this admin's new-request email preference in one batch. */
export async function saveAccessSettingsAction(changes: {
  mode?: SignupMode;
  notify?: boolean;
}): Promise<ActionResult> {
  if (changes.mode !== undefined) {
    const result = await apiAction("PUT", "/api/admin/signup-mode", { mode: changes.mode });
    if (!result.ok) return result;
    revalidatePath(ROUTES.REGISTER);
  }
  if (changes.notify !== undefined) {
    const result = await apiAction("PUT", "/api/admin/access-requests/notifications", { enabled: changes.notify });
    if (!result.ok) return result;
  }
  revalidatePath(ROUTES.PLATFORM_ACCESS_REQUESTS);
  return { ok: true };
}
