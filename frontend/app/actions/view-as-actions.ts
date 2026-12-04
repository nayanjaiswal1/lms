"use server";

import { redirect } from "next/navigation";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

export async function startViewAsAction(userId: string, reason: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/admin/platform/users/${userId}/view-as`, { reason: reason.trim() });
  if (result.error) return result;
  redirect(ROUTES.DASHBOARD);
}

export async function endViewAsAction(userId: string): Promise<ActionResult> {
  const result = await apiAction("POST", "/api/auth/view-as/end");
  if (result.error) return result;
  redirect(ROUTES.platformUser(userId));
}
