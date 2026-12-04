"use server";

import { revalidatePath } from "next/cache";

import type { LearningLoad } from "@/lib/learning-load/load";
import { fetchLearningLoad } from "@/lib/learning-load/server";
import ROUTES from "@/lib/routes";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";

export async function getLearningLoadAction(): Promise<ActionResult<LearningLoad>> {
  try {
    return { ok: true, data: await fetchLearningLoad() };
  } catch {
    return { ok: false, error: "Couldn't check what you have in progress." };
  }
}

export async function setFocusRemindersAction(on: boolean): Promise<ActionResult> {
  const result = await apiAction("POST", "/api/user/onboarding", { ui_prefs: { focus_nudge: on ? "on" : "off" } });
  if (result.ok) revalidatePath(ROUTES.DASHBOARD);
  return result;
}
