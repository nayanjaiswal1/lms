"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";

export async function setAiBudgetAction(orgId: string, monthlyBudgetUsd: number | null): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/platform/ai-usage/orgs/${orgId}/budget`, { monthly_budget_usd: monthlyBudgetUsd });
  if (!result.error) revalidatePath(ROUTES.PLATFORM_AI_USAGE_ORGS);
  return result;
}
