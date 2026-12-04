"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";

export interface RecapAnswers {
  nightly?: boolean;
  weekly?: boolean;
}

export async function setRecapAction(answers: RecapAnswers): Promise<ActionResult> {
  const result = await apiAction("PUT", "/api/me/recap", answers);
  if (result.ok) revalidatePath("/", "layout");
  return result;
}
