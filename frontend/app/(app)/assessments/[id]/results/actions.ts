"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@/lib/pagination";
import type { AttemptRow } from "@/lib/assessments/types";

export async function loadMoreAttemptsAction(assessmentId: string, cursor: string): Promise<ActionResult<Page<AttemptRow>>> {
  return apiActionPage<AttemptRow>(`/api/assessments/${encodeURIComponent(assessmentId)}/attempts`, cursor);
}
