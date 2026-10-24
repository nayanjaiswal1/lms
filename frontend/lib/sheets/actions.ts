"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import type { JSONContent } from "@tiptap/react";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type {
  AddItemInput,
  CombineSheetsInput,
  CreateSheetInput,
  ImportedSheetItem,
  ProgressStatus,
  Sheet,
  SheetItem,
  UpdateSheetInput,
  UserSheetSettings,
} from "@/lib/server/sheets";

export async function createSheetAction(input: CreateSheetInput): Promise<ActionResult<Sheet>> {
  const result = await apiAction<Sheet>("POST", "/api/sheets", input);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function updateSheetAction(sheetId: string, input: UpdateSheetInput): Promise<ActionResult<Sheet>> {
  const result = await apiAction<Sheet>("PATCH", `/api/sheets/${sheetId}`, input);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function deleteSheetAction(sheetId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/sheets/${sheetId}`);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// Bound to the sheet id + slug as a form action on the join page. A bare
// `<form action={fn}>` (no useActionState) requires fn to return void, so
// failure can't be returned as an ActionResult — it redirects back to the
// join page with a flash `?error=1` instead. Success redirects straight into
// the sheet, so the join flow needs no client component at all.
export async function joinSheetAction(sheetId: string, slug: string): Promise<void> {
  const result = await apiAction("POST", `/api/sheets/${sheetId}/subscribe`);
  if (!result.ok) {
    redirect(`${ROUTES.sheetJoin(slug)}?error=1`);
  }
  revalidatePath(ROUTES.SHEETS, "layout");
  redirect(ROUTES.sheet(slug));
}

export async function combineSheetsAction(input: CombineSheetsInput): Promise<ActionResult<Sheet>> {
  const result = await apiAction<Sheet>("POST", "/api/sheets/combine", input);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function addSheetItemAction(
  sheetId: string,
  input: AddItemInput,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("POST", `/api/sheets/${sheetId}/items`, input);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}


export async function deleteSheetItemAction(sheetId: string, itemId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/sheets/${sheetId}/items/${itemId}`);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function importSheetItemsExcelAction(
  formData: FormData,
): Promise<ActionResult<ImportedSheetItem[]>> {
  return apiUpload<ImportedSheetItem[]>("/api/sheets/import/excel", formData);
}

export async function subscribeSheetAction(sheetId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/sheets/${sheetId}/subscribe`);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function unsubscribeSheetAction(sheetId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/sheets/${sheetId}/subscribe`);
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function updateProgressAction(
  topicTag: string,
  status: ProgressStatus,
  sheetId?: string,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, {
    status,
    sheet_id: sheetId,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// "I revised this": stores a dated revision (today unless reviewedAt, a past
// date, is given) and dates the next step per the sheet's schedule.
export async function recordReviewAction(
  topicTag: string,
  sheetId: string,
  reviewedAt?: string,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("POST", `/api/progress/${encodeURIComponent(topicTag)}/reviews`, {
    sheet_id: sheetId,
    reviewed_at: reviewedAt,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// Corrects the date of revision number `reviewNo` (1-based).
export async function updateReviewDateAction(
  topicTag: string,
  sheetId: string,
  reviewNo: number,
  reviewedAt: string,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>(
    "PATCH",
    `/api/progress/${encodeURIComponent(topicTag)}/reviews/${reviewNo}`,
    { sheet_id: sheetId, reviewed_at: reviewedAt },
  );
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function undoLastReviewAction(topicTag: string, sheetId: string): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>(
    "DELETE",
    `/api/progress/${encodeURIComponent(topicTag)}/reviews/last?sheet_id=${encodeURIComponent(sheetId)}`,
  );
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// Clears every revision and restarts the schedule from the solve date.
export async function resetReviewsAction(topicTag: string, sheetId: string): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>(
    "DELETE",
    `/api/progress/${encodeURIComponent(topicTag)}/reviews?sheet_id=${encodeURIComponent(sheetId)}`,
  );
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// Moves the next revision of an already-solved item to a chosen date.
export async function updateProgressRevisionAction(
  topicTag: string,
  revisionAt: string,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, {
    revision_at: revisionAt,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// "No revision needed": true takes the problem out of revising (history kept), false resumes
// its schedule from the latest milestone.
export async function setNoRevisionAction(
  topicTag: string,
  sheetId: string,
  noRevision: boolean,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, {
    no_revision: noRevision,
    sheet_id: sheetId,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function updateSheetSettingsAction(
  sheetId: string,
  revisionIntervals: number[],
): Promise<ActionResult<UserSheetSettings>> {
  const result = await apiAction<UserSheetSettings>("PUT", "/api/sheets/settings", {
    sheet_id: sheetId,
    revision_intervals: revisionIntervals,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

export async function updateProgressStarredAction(
  topicTag: string,
  starred: boolean,
): Promise<ActionResult<SheetItem>> {
  const result = await apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, {
    starred,
  });
  if (result.ok) revalidatePath(ROUTES.SHEETS, "layout");
  return result;
}

// No revalidatePath: this autosaves every couple seconds while the user
// types, and refreshing the whole items list mid-keystroke would remount
// every note editor on the page (same reasoning as lib/wiki/actions.ts).
export async function updateProgressNotesAction(
  topicTag: string,
  notes: JSONContent,
): Promise<ActionResult<SheetItem>> {
  return apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, { notes });
}
