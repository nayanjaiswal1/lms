"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import type { JSONContent } from "@tiptap/react";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { ProgressUpdate } from "@/lib/paths/progress-ops";
import type {
  AddItemInput,
  CombinePathsInput,
  CreatePathInput,
  GenerateRoadmapInput,
  ImportedPathItem,
  LearningPath,
  PathItem,
  PathPreferences,
  UpdatePathInput,
  UserPathSettings,
} from "@/lib/server/paths";

export async function createPathAction(input: CreatePathInput): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", "/api/paths", input);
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

// Bound to the path id + slug as a form action on the join page. A bare
// `<form action={fn}>` (no useActionState) requires fn to return void, so
// failure can't be returned as an ActionResult — it redirects back to the
// join page with a flash `?error=1` instead. Success redirects straight into
// the path, so the join flow needs no client component at all.
export async function joinPathAction(pathId: string, slug: string): Promise<void> {
  const result = await apiAction("POST", `/api/paths/${pathId}/subscribe`);
  if (!result.ok) {
    redirect(`${ROUTES.pathJoin(slug)}?error=1`);
  }
  revalidatePath(ROUTES.PATHS, "layout");
  redirect(ROUTES.learningPath(slug));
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
// types, and refreshing the whole items list mid-keystroke would remount
// every note editor on the page (same reasoning as lib/wiki/actions.ts).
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
  input: Partial<NonNullable<PathPreferences>>,
): Promise<ActionResult<PathPreferences>> {
  return apiAction<PathPreferences>("PUT", "/api/paths/preferences", input);
}

// Roadmaps (paths with kind "roadmap"): generation is an async job, so these return the shell/updated path and the
// detail page polls until its status leaves "generating".
export async function generateRoadmapAction(input: GenerateRoadmapInput): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", "/api/paths/generate", input);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function regenerateRoadmapAction(pathId: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/regenerate`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function replanRoadmapAction(pathId: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/replan`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

// Copies a public roadmap (path + items) into a new roadmap owned by the caller.
export async function forkRoadmapAction(pathId: string): Promise<ActionResult<LearningPath>> {
  const result = await apiAction<LearningPath>("POST", `/api/paths/${pathId}/fork`);
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}
