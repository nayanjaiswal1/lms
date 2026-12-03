"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";

interface AssignInput {
  content_type: "course" | "path";
  content_id: string;
  assignee_type: "user" | "group";
  assignee_ids: string[];
  due_at: string | null;
  remind_days_before: number;
}

/** Assigns the content to every picked group or person and enrols them. */
export async function createAssignmentAction(input: AssignInput): Promise<ActionResult<{ ids: string[] }>> {
  const result = await apiAction<{ ids: string[] }>("POST", "/api/org/assignments", input);
  if (result.ok) revalidatePath(ROUTES.ORG_ASSIGNMENTS);
  return result;
}

/** Changes an assignment's due date (null clears it) and reminder lead time. */
export async function updateAssignmentAction(
  id: string,
  input: { due_at: string | null; remind_days_before: number },
): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/org/assignments/${id}`, input);
  if (result.ok) {
    revalidatePath(ROUTES.ORG_ASSIGNMENTS);
    revalidatePath(ROUTES.orgAssignment(id));
  }
  return result;
}

/** Removes the requirement; recipients stay enrolled with their progress. */
export async function deleteAssignmentAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/org/assignments/${id}`);
  if (result.ok) revalidatePath(ROUTES.ORG_ASSIGNMENTS);
  return result;
}
