"use server";

import { revalidatePath } from "next/cache";

import { REJECT_NOTE_MAX } from "@/lib/change-requests";
import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";

function refresh() {
  revalidatePath(ROUTES.PLATFORM_CHANGE_REQUESTS);
  revalidatePath(ROUTES.PLATFORM_CHANGE_REQUESTS_HISTORY);
}

export async function approveChangeRequestAction(id: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/admin/change-requests/${id}/approve`, {});
  if (result.ok) refresh();
  return result;
}

export async function rejectChangeRequestAction(id: string, note: string): Promise<ActionResult> {
  const trimmed = note.trim();
  if (!trimmed) return { error: "Add a note so the organization knows why." };
  if (trimmed.length > REJECT_NOTE_MAX) return { error: `Keep the note under ${REJECT_NOTE_MAX} characters.` };
  const result = await apiAction("POST", `/api/admin/change-requests/${id}/reject`, { note: trimmed });
  if (result.ok) refresh();
  return result;
}
