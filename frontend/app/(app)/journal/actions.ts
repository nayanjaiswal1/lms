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
  if (result.ok) revalidatePath(ROUTES.JOURNAL);
  return result;
}

export async function updateJournalEntryAction(
  id: string,
  input: UpdateJournalEntryInput,
): Promise<ActionResult<JournalEntry>> {
  const result = await apiAction<JournalEntry>("PATCH", `/api/entries/${encodeURIComponent(id)}`, input);
  if (result.ok) revalidatePath(ROUTES.JOURNAL);
  return result;
}

export async function deleteJournalEntryAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/entries/${encodeURIComponent(id)}`);
  if (result.ok) revalidatePath(ROUTES.JOURNAL);
  return result;
}

export async function mergeJournalEntriesAction(
  keepId: string,
  otherId: string,
): Promise<ActionResult<MergeJournalEntriesResult>> {
  const result = await apiAction<MergeJournalEntriesResult>("POST", `/api/entries/${encodeURIComponent(keepId)}/merge`, {
    other_id: otherId,
  });
  if (result.ok) revalidatePath(ROUTES.JOURNAL);
  return result;
}

export async function undoJournalMergeAction(batch: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/review/merges/${encodeURIComponent(batch)}/undo`);
  if (result.ok) revalidatePath(ROUTES.JOURNAL);
  return result;
}

export async function restoreJournalEntryVersionAction(id: string, versionId: string): Promise<ActionResult<JournalEntry>> {
  const result = await apiAction<JournalEntry>(
    "POST",
    `/api/entries/${encodeURIComponent(id)}/versions/${encodeURIComponent(versionId)}/restore`,
  );
  if (result.ok) {
    revalidatePath(ROUTES.JOURNAL);
    revalidatePath(ROUTES.journalEdit(id));
  }
  return result;
}

export async function structureJournalEntryAction(text: string): Promise<ActionResult<StructureJournalEntryResult>> {
  return apiAction<StructureJournalEntryResult>("POST", "/api/entries/structure", { text });
}
