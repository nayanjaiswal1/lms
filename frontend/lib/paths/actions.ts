"use server";

import { revalidatePath } from "next/cache";
import type { JSONContent } from "@tiptap/react";
import { apiAction, apiActionPublic, apiUpload, idempotencyHeader } from "@/lib/server/api";
import { getPathItems } from "@/lib/server/paths";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { ProgressUpdate } from "@/lib/paths/progress-ops";
import type {
  AddItemInput,
  BuddyAction,
  BuddyInvitePreview,
  BuddyLink,
  CombinePathsInput,
  CreatePathInput,
  GeneratePathInput,
  ImportedPathItem,
  LearningPath,
  PathBuddy,
  PathItem,
  PathPreferences,
  UpdateGroupInput,
  UpdateItemInput,
  UpdatePathInput,
  UserPathSettings,
} from "@/lib/server/paths";

export async function createPathAction(input: CreatePathInput): Promise<ActionResult<LearningPath>> {
  // The person typed this name on purpose; the near-duplicate guard (force_new) is for the AI connector.
  const result = await apiAction<LearningPath>("POST", "/api/paths", { ...input, force_new: true });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function updatePathAction(pathId: string, input: UpdatePathInput): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("PATCH", `/api/paths/${pathId}`, input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function deletePathAction(pathId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/paths/${pathId}`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function combinePathsAction(input: CombinePathsInput): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", "/api/paths/combine", input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function addPathItemAction(
  pathId: string,
  input: AddItemInput,
): Promise<ActionResult<PathItem>> {
  const result = await apiAction<PathItem>("POST", `/api/paths/${pathId}/items`, input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function updatePathItemAction(
  pathId: string,
  itemId: string,
  input: UpdateItemInput,
): Promise<ActionResult<PathItem>> {
  const result = await apiAction<PathItem>("PATCH", `/api/paths/${pathId}/items/${itemId}`, input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function updateGroupAction(pathId: string, input: UpdateGroupInput): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/paths/${pathId}/groups`, input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Sets the caller's "Day 1" for a path; every item's due date follows from it.
export async function startPathAction(pathId: string, startedOn: string): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/paths/${pathId}/start`, { started_on: startedOn });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Leaves the paused day behind and starts the next one today; the open items stay as carried over.
export async function moveOnAction(pathId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/paths/${pathId}/advance`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Sets (HH:MM, the caller's local time) or clears (null) the caller's daily reminder for a path.
export async function remindPathAction(pathId: string, remindTime: string | null): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/paths/${pathId}/remind`, { remind_time: remindTime });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function deletePathItemAction(pathId: string, itemId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/paths/${pathId}/items/${itemId}`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function importPathItemsExcelAction(
  formData: FormData,
): Promise<ActionResult<ImportedPathItem[]>> {
  return apiUpload<ImportedPathItem[]>("/api/paths/import/excel", formData);
}

export async function subscribePathAction(pathId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/paths/${pathId}/subscribe`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function unsubscribePathAction(pathId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/paths/${pathId}/subscribe`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Saves a batch of progress changes (status, star, revisions...) for many problems in one request and one
// transaction; the path page's debounced save queue is its only caller.
export async function bulkProgressAction(
  pathId: string,
  updates: ProgressUpdate[],
): Promise<ActionResult<{ items: PathItem[] }>> {
  const result = await apiAction<{ items: PathItem[] }>("POST", "/api/progress/bulk", {
    path_id: pathId,
    updates,
  });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Restores a whole sheet's progress backup: every change lands in one transaction, or none does.
export async function importPathProgressAction(
  pathId: string,
  updates: ProgressUpdate[],
): Promise<ActionResult<{ items: PathItem[] }>> {
  const result = await apiAction<{ items: PathItem[] }>("POST", `/api/paths/${pathId}/progress/import`, { updates });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Puts the sheet's own problems back to untouched (status, revisions, stars) in one request; problems that are also on
// another sheet keep their progress and are counted in kept_shared.
export async function resetPathProgressAction(pathId: string): Promise<ActionResult<{ kept_shared: number }>> {
  const result = await apiAction<{ kept_shared: number }>("POST", `/api/paths/${pathId}/progress/reset`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function updatePathSettingsAction(
  pathId: string,
  revisionIntervals: number[],
): Promise<ActionResult<UserPathSettings>> {
  const result = await apiAction<UserPathSettings>("PUT", "/api/paths/settings", {
    path_id: pathId,
    revision_intervals: revisionIntervals,
  });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// No revalidatePath: this autosaves every couple seconds while the user
// types, and revalidating re-runs the whole path page (items, preferences, daily log, buddies, mistakes) on
// every save and remounts every note editor (same reasoning as lib/wiki/actions.ts). The editor refreshes the
// page data once, when the user leaves the note (path-note-editor-inner.tsx).
export async function updateProgressNotesAction(
  topicTag: string,
  notes: JSONContent,
): Promise<ActionResult<PathItem>> {
  return apiAction<PathItem>("PATCH", `/api/progress/${encodeURIComponent(topicTag)}`, { notes });
}

// Saves the view (list/table) and/or grouping the user just picked on the path page, on their account, so the
// next path they open (on any browser) starts that way. Fire-and-forget from the toggles; the page the click
// navigates to already carries the choice in its URL, so nothing needs revalidating.
export async function savePathPreferencesAction(
  input: Partial<Omit<PathPreferences, "dismissed_notices">> & { dismiss_notice?: string },
): Promise<ActionResult<PathPreferences>> {
  return apiAction<PathPreferences>("PUT", "/api/paths/preferences", input);
}

// Generated paths: generation is an async job, so these return the shell/updated path and the
// detail page polls until its status leaves "generating".
export async function generatePathAction(
  input: GeneratePathInput,
  idempotencyKey: string,
): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", "/api/paths/generate", input, idempotencyHeader(idempotencyKey));
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function regeneratePathAction(pathId: string, idempotencyKey: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/regenerate`, undefined, idempotencyHeader(idempotencyKey));
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function replanPathAction(pathId: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/replan`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Copies a viewable path (path + items) into a new one owned by the caller.
export async function forkPathAction(pathId: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/fork`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Items per bulk request (the backend caps one request at 100 problems).
const IMPORT_CHUNK = 100;

/**
 * Marks as done, on the caller's own copy of a path, the items a guest ticked in the browser. `positions` are
 * 1-based places in path order (a fork keeps the source's order); `guestId` lets the server drop the guest's
 * anonymous community-stats row. Each chunk of 100 is one all-or-nothing request.
 */
export async function importGuestProgressAction(
  forkSlug: string,
  forkId: string,
  positions: number[],
  guestId: string | null,
): Promise<ActionResult<{ imported: number }>> {
  const items = await getPathItems(forkSlug).catch(() => null);
  if (!items) return { error: "Couldn't read your copy of the path to import progress." };
  const tags = positions.filter((p) => p >= 1 && p <= items.items.length).map((p) => items.items[p - 1].topic_tag);
  return markDone(forkId, tags, guestId);
}

/**
 * Marks as done, on a system list the caller has just subscribed to, the items a guest ticked in the browser.
 * Progress is keyed by `topic_tag`, so the refs apply as they are; any not in the list are dropped.
 */
export async function importGuestListProgressAction(
  slug: string,
  listId: string,
  refs: string[],
  guestId: string | null,
): Promise<ActionResult<{ imported: number }>> {
  const items = await getPathItems(slug).catch(() => null);
  if (!items) return { error: "Couldn't read the list to import progress." };
  const known = new Set(items.items.map((i) => i.topic_tag));
  return markDone(listId, refs.filter((r) => known.has(r)), guestId);
}

async function markDone(pathId: string, tags: string[], guestId: string | null): Promise<ActionResult<{ imported: number }>> {
  let imported = 0;
  for (let i = 0; i < tags.length; i += IMPORT_CHUNK) {
    const chunk = tags.slice(i, i + IMPORT_CHUNK);
    const result = await apiAction<{ items: PathItem[] }>("POST", "/api/progress/bulk", {
      path_id: pathId,
      updates: chunk.map((topic_tag) => ({ topic_tag, ops: [{ type: "status", status: "done" }] })),
      ...(guestId ? { guest_id: guestId } : {}),
    });
    if (!result.ok) return { error: result.error ?? "Couldn't import your progress.", data: { imported } };
    imported += chunk.length;
  }
  revalidatePath(ROUTES.PATHS, "layout");
  return { ok: true, data: { imported } };
}

// Study buddy: a reusable join link the owner switches on or off. Writes go through here so the panel refreshes afterwards.
export async function setBuddyLinkAction(pathId: string, enabled: boolean): Promise<ActionResult<BuddyLink>> {
  const result = await apiAction<BuddyLink>("PUT", `/api/paths/${pathId}/buddies/link`, { enabled });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function updateBuddyAction(
  pathId: string,
  buddyId: string,
  change: { action: BuddyAction } | { shares_notes: boolean },
): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/paths/${pathId}/buddies/${buddyId}`, change);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// What a join link points at, for the confirm dialog; fails for an unknown, switched-off or own link.
export async function previewBuddyLinkAction(token: string): Promise<ActionResult<BuddyInvitePreview>> {
  return apiAction<BuddyInvitePreview>("POST", "/api/path-buddies/preview", { token });
}

// Who invited whom to what, for a visitor who is not signed in yet; nothing else about the path is exposed.
export async function peekBuddyLinkAction(token: string): Promise<ActionResult<Pick<BuddyInvitePreview, "inviter_name" | "path_title">>> {
  return apiActionPublic("POST", "/api/path-buddies/peek", { token });
}

// Sends a join request for a link token (from ?buddyToken=); the link owner accepts or declines it.
export async function joinBuddyLinkAction(token: string): Promise<ActionResult<PathBuddy>> {
  return apiAction<PathBuddy>("POST", "/api/path-buddies/join", { token });
}

// The day's free-text log; autosaved like notes, so no revalidatePath (it would remount the editors).
export async function saveDailyLogAction(pathId: string, date: string, text: string): Promise<ActionResult> {
  return apiAction("PUT", `/api/paths/${pathId}/daily-log`, { date, text });
}
