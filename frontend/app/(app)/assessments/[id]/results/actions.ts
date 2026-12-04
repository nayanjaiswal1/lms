"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { AttemptRow } from "@/lib/assessments/types";
import type { PublicCandidate } from "@/lib/server/public";

export async function loadMoreAttemptsAction(assessmentId: string, cursor: string): Promise<ActionResult<Page<AttemptRow>>> {
  return apiActionPage<AttemptRow>(`/api/assessments/${encodeURIComponent(assessmentId)}/attempts`, cursor);
}

export async function loadMoreCandidatesAction(assessmentId: string, cursor: string): Promise<ActionResult<Page<PublicCandidate>>> {
  return apiActionPage<PublicCandidate>(`/api/assessments/${encodeURIComponent(assessmentId)}/candidates`, cursor);
}
