"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import type { JSONContent } from "@tiptap/react";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { ProgressUpdate } from "@/lib/sheets/progress-ops";
import type {
  AddItemInput,
  CombineSheetsInput,
  CreateSheetInput,
  ImportedSheetItem,
  Sheet,
  SheetItem,
  SheetPreferences,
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

// Saves a batch of progress changes (status, star, revisions...) for many problems in one request and one
// transaction; the sheet page's debounced save queue is its only caller.
export async function bulkProgressAction(
  sheetId: string,
  updates: ProgressUpdate[],
): Promise<ActionResult<{ items: SheetItem[] }>> {
  const result = await apiAction<{ items: SheetItem[] }>("POST", "/api/progress/bulk", {
    sheet_id: sheetId,
    updates,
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

// No revalidatePath: this autosaves every couple seconds while the user
// types, and refreshing the whole items list mid-keystroke would remount
// every note editor on the page (same reasoning as lib/wiki/actions.ts).
export async function updateProgressNotesAction(
  topicTag: string,
  notes: JSONContent,
): Promise<ActionResult<SheetItem>> {
  return apiAction<SheetItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, { notes });
}

// Saves the view (list/table) and/or grouping the user just picked on the sheet page, on their account, so the
// next sheet they open (on any browser) starts that way. Fire-and-forget from the toggles; the page the click
// navigates to already carries the choice in its URL, so nothing needs revalidating.
export async function saveSheetPreferencesAction(
  input: Partial<NonNullable<SheetPreferences>>,
): Promise<ActionResult<SheetPreferences>> {
  return apiAction<SheetPreferences>("PUT", "/api/sheets/preferences", input);
}
