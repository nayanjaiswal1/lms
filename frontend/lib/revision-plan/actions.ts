"use server";

import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { RevisionPlan } from "@/lib/server/revision-plan";

export async function generateRevisionPlanAction(courseID: string): Promise<ActionResult<RevisionPlan>> {
  return apiAction<RevisionPlan>("POST", `/api/courses/${courseID}/revision-plan`);
}
