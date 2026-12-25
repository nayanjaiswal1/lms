"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { PlacementQuestion, PlacementSettings, PlacementStatus } from "./types";

export async function startPlacementAction(pathId: string): Promise<ActionResult<{ questions: PlacementQuestion[] }>> {
  return apiAction<{ questions: PlacementQuestion[] }>("POST", `/api/paths/${pathId}/placement`);
}

export async function submitPlacementAction(pathId: string, answers: Record<string, string[]>): Promise<ActionResult<PlacementStatus>> {
  const result = await apiAction<PlacementStatus>("POST", `/api/paths/${pathId}/placement/submit`, { answers });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function skipTopicsAction(pathId: string, topicTags: string[]): Promise<ActionResult<PlacementStatus>> {
  const result = await apiAction<PlacementStatus>("POST", `/api/paths/${pathId}/placement/skip`, { topic_tags: topicTags });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function setAdaptiveAction(pathId: string, adaptive: boolean): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/paths/${pathId}/adaptive`, { adaptive });
  if (result.ok) revalidatePath(ROUTES.PATHS, "layout");
  return result;
}

export async function savePlacementSettingsAction(input: PlacementSettings): Promise<ActionResult<PlacementSettings>> {
  return apiAction<PlacementSettings>("PUT", "/api/org/placement-settings", input);
}
