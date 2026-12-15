"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import type { Contest, ContestInput, ProblemOption } from "@/lib/contests/types";
import ROUTES from "@/lib/routes";

const contestPath = (id: string) => `/api/contests/${encodeURIComponent(id)}`;

function refresh(id?: string) {
  revalidatePath(ROUTES.CONTESTS);
  if (id) revalidatePath(ROUTES.contest(id));
}

export async function createContestAction(input: ContestInput): Promise<ActionResult<Contest>> {
  const result = await apiAction<Contest>("POST", "/api/contests", input);
  if (result.ok) refresh();
  return result;
}

export async function updateContestAction(id: string, input: ContestInput): Promise<ActionResult<Contest>> {
  const result = await apiAction<Contest>("PUT", contestPath(id), input);
  if (result.ok) refresh(id);
  return result;
}

export async function publishContestAction(id: string): Promise<ActionResult<Contest>> {
  const result = await apiAction<Contest>("POST", `${contestPath(id)}/publish`);
  if (result.ok) refresh(id);
  return result;
}

export async function deleteContestAction(id: string): Promise<ActionResult<null>> {
  const result = await apiAction<null>("DELETE", contestPath(id));
  if (result.ok) refresh();
  return result;
}

export async function registerContestAction(id: string): Promise<ActionResult<Contest>> {
  const result = await apiAction<Contest>("POST", `${contestPath(id)}/register`);
  if (result.ok) refresh(id);
  return result;
}

export async function searchContestProblemsAction(query: string): Promise<ActionResult<ProblemOption[]>> {
  return apiAction<ProblemOption[]>("GET", `/api/contests/problem-options?q=${encodeURIComponent(query)}`);
}
