"use server";

import { apiAction, apiGet, type ActionResult } from "@/lib/server/api";
import type { VisitLists } from "@/lib/finder/visits";

const LOAD_ERROR = "Could not load your visits";

/** Counts of page opens since the last report, sent as one request (backend: one transaction). */
export async function recordVisitsAction(visits: { path: string; count: number }[]): Promise<ActionResult> {
  return apiAction("POST", "/api/me/page-visits", { visits });
}

export async function getVisitListsAction(): Promise<ActionResult<VisitLists>> {
  try {
    return { ok: true, data: await apiGet<VisitLists>("/api/me/page-visits") };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : LOAD_ERROR };
  }
}
