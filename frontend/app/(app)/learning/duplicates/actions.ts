"use server";

import { revalidatePath } from "next/cache";

import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { DuplicatePage } from "@/lib/server/dedupe";

interface MergeResult {
  batch: string;
  kind: string;
  kept_id: string;
}

function refresh() {
  revalidatePath(ROUTES.LEARNING, "layout");
  revalidatePath(ROUTES.JOURNAL);
  revalidatePath(ROUTES.PATHS, "layout");
}

export async function loadDuplicatesAction(offset: number): Promise<ActionResult<DuplicatePage>> {
  return apiAction<DuplicatePage>("GET", `/api/review/duplicates?offset=${offset}`);
}

export async function mergeDuplicateAction(id: string, keep: "a" | "b"): Promise<ActionResult<MergeResult>> {
  const result = await apiAction<MergeResult>("POST", `/api/review/duplicates/${encodeURIComponent(id)}/merge`, { keep });
  if (result.ok) refresh();
  return result;
}

export async function dismissDuplicateAction(id: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/review/duplicates/${encodeURIComponent(id)}/dismiss`);
  if (result.ok) revalidatePath(ROUTES.LEARNING, "layout");
  return result;
}

export async function undoMergeAction(batch: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/review/merges/${encodeURIComponent(batch)}/undo`);
  if (result.ok) refresh();
  return result;
}

export async function scanDuplicatesAction(): Promise<ActionResult<{ count: number }>> {
  const result = await apiAction<{ count: number }>("POST", "/api/review/scan");
  if (result.ok) revalidatePath(ROUTES.LEARNING, "layout");
  return result;
}
