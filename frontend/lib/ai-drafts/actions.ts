"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import ROUTES from "@/lib/routes";
import type { AIDraft, DraftRequest } from "./types";

export async function loadMoreDraftsAction(cursor: string): Promise<ActionResult<Page<AIDraft>>> {
  return apiActionPage<AIDraft>("/api/ai-drafts", cursor);
}

export async function createDraftAction(input: DraftRequest): Promise<ActionResult<AIDraft>> {
  const result = await apiAction<AIDraft>("POST", "/api/ai-drafts", input);
  if (result.ok) revalidatePath(ROUTES.AI_DRAFTS);
  return result;
}

async function change(id: string, method: string, path: string, body: unknown): Promise<ActionResult<AIDraft>> {
  const result = await apiAction<AIDraft>(method, `/api/ai-drafts/${id}${path}`, body);
  if (result.ok) revalidatePath(ROUTES.aiDraft(id));
  return result;
}

export async function refineDraftAction(id: string, instructions: string): Promise<ActionResult<AIDraft>> {
  return change(id, "POST", "/refine", { instructions });
}

export async function editDraftAction(id: string, content: unknown): Promise<ActionResult<AIDraft>> {
  return change(id, "PUT", "", { content });
}

export async function undoDraftAction(id: string): Promise<ActionResult<AIDraft>> {
  return change(id, "POST", "/undo", {});
}

export async function publishDraftAction(id: string, acceptWarnings: boolean): Promise<ActionResult<AIDraft>> {
  return change(id, "POST", "/publish", { accept_warnings: acceptWarnings });
}

export async function deleteDraftAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/ai-drafts/${id}`);
  if (result.ok) revalidatePath(ROUTES.AI_DRAFTS);
  return result;
}
