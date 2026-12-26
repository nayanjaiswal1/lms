"use server";

import { revalidatePath } from "next/cache";
import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";
import { getCurrentOrgId } from "@/lib/server/claims";

export async function inviteStudentAction(email: string): Promise<ActionResult<{ token: string }>> {
  const result = await apiAction<{ token: string }>("POST", `/api/orgs/${await getCurrentOrgId()}/invites`, { email, role: "learner" });
  if (result.ok) revalidatePath(ROUTES.STUDENTS);
  return result;
}

export async function recordPaymentAction(input: {
  user_id: string;
  credits: number;
  amount_cents: number;
  note: string;
}): Promise<ActionResult<{ balance: number }>> {
  const result = await apiAction<{ balance: number }>("POST", "/api/session-booking/credits/payment", input);
  if (result.ok) revalidatePath(ROUTES.student(input.user_id));
  return result;
}
