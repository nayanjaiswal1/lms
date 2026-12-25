"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

export async function setExperimentRunningAction(key: string, running: boolean): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/admin/platform/experiments/${key}/running`, { running });
  if (result.ok) revalidatePath(ROUTES.PLATFORM_EXPERIMENTS);
  return result;
}
