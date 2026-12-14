"use server";

import { revalidatePath } from "next/cache";

import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type {
  CreateJournalEntryInput,
  CreateJournalEntryResult,
  JournalEntry,
  MergeJournalEntriesResult,
  StructureJournalEntryResult,
  UpdateJournalEntryInput,
} from "@/lib/server/entries";

export async function createJournalEntryAction(
  input: CreateJournalEntryInput,
): Promise<ActionResult<CreateJournalEntryResult>> {
  const result = await apiAction<CreateJournalEntryResult>("POST", "/api/entries", input);
  if (result.ok) revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return result;
}

export async function updateJournalEntryAction(
  id: string,
  input: UpdateJournalEntryInput,
): Promise<ActionResult<JournalEntry>> {
  const result = await apiAction<JournalEntry>("PATCH", `/api/entries/${encodeURIComponent(id)}`, input);
  if (result.ok) revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return result;
}

export async function deleteJournalEntryAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/entries/${encodeURIComponent(id)}`);
  if (result.ok) revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return result;
}

export async function mergeJournalEntriesAction(
  keepId: string,
  otherId: string,
): Promise<ActionResult<MergeJournalEntriesResult>> {
  const result = await apiAction<MergeJournalEntriesResult>("POST", `/api/entries/${encodeURIComponent(keepId)}/merge`, {
    other_id: otherId,
  });
  if (result.ok) revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return result;
}

export async function undoJournalMergeAction(
  keepId: string,
  keepContentBeforeMerge: string,
  removed: JournalEntry,
): Promise<ActionResult> {
  const restoreKept = await apiAction("PATCH", `/api/entries/${encodeURIComponent(keepId)}`, {
    content: keepContentBeforeMerge,
  });
  if (!restoreKept.ok) return restoreKept;

  const recreateRemoved = await apiAction("POST", "/api/entries", {
    entry_date: removed.entry_date,
    category: removed.category,
    subcategory: removed.subcategory,
    title: removed.title,
    content: removed.content,
  });
  if (!recreateRemoved.ok) return recreateRemoved;

  revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return { ok: true };
}

export async function structureJournalEntryAction(text: string): Promise<ActionResult<StructureJournalEntryResult>> {
  return apiAction<StructureJournalEntryResult>("POST", "/api/entries/structure", { text });
}
