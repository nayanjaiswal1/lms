"use server";

import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { CodingItem } from "@/lib/server/interview-prep";

export async function submitCodingItemAction(
  planId: string,
  roundId: string,
  itemId: string,
  code: string,
  language: string,
): Promise<ActionResult<CodingItem>> {
  const result = await apiAction<CodingItem>(
    "POST",
    `/api/interview-prep/${planId}/rounds/${roundId}/items/${itemId}/submit`,
    { code, language },
  );
  if (result.ok) revalidatePath(ROUTES.interviewPrepCoding(planId));
  return result;
}
