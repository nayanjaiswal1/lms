"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";

const BASE = "/api/admin/feature-groups";

async function mutate(method: "POST" | "PUT" | "DELETE", path: string, payload?: unknown): Promise<ActionResult> {
  const result = await apiAction(method, `${BASE}${path}`, payload);
  if (result.ok) revalidatePath(ROUTES.PLATFORM_FEATURE_GROUPS, "layout");
  return result;
}

const groupPath = (slug: string) => `/${encodeURIComponent(slug)}`;

export async function createFeatureGroupAction(input: { slug: string; name: string; description: string }): Promise<ActionResult> {
  return mutate("POST", "", input);
}

export async function setGroupFeatureAction(slug: string, key: string, assigned: boolean): Promise<ActionResult> {
  return mutate(assigned ? "PUT" : "DELETE", `${groupPath(slug)}/features/${encodeURIComponent(key)}`);
}

export async function setGroupRolloutAction(slug: string, key: string, rolloutPct: number): Promise<ActionResult> {
  return mutate("PUT", `${groupPath(slug)}/features/${encodeURIComponent(key)}/rollout`, { rollout_pct: rolloutPct });
}

export async function addGroupMemberAction(slug: string, email: string): Promise<ActionResult> {
  return mutate("POST", `${groupPath(slug)}/members`, { email });
}

export async function removeGroupMemberAction(slug: string, userId: string): Promise<ActionResult> {
  return mutate("DELETE", `${groupPath(slug)}/members/${encodeURIComponent(userId)}`);
}
