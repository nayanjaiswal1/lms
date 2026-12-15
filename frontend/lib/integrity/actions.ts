"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import type { FlagStatus } from "@/lib/integrity/types";
import ROUTES from "@/lib/routes";

export async function reviewSimilarityFlagAction(id: string, status: FlagStatus): Promise<ActionResult<null>> {
  const result = await apiAction<null>("PUT", `/api/similarity-flags/${encodeURIComponent(id)}`, { status });
  if (result.ok) {
    revalidatePath(ROUTES.CODE_SIMILARITY, "layout");
  }
  return result;
}
