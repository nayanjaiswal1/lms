"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";

/** Approve queues an ordinary learner invite into the default org; decline just closes the request. */
export async function reviewAccessRequestAction(id: string, decision: "approve" | "decline"): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/admin/access-requests/${id}/${decision}`);
  if (result.ok) revalidatePath(ROUTES.PLATFORM_ACCESS_REQUESTS);
  return result;
}
