"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { DiscoverWorkspace } from "@/lib/workspace/discover-types";
import ROUTES from "@/lib/routes";

export async function loadMoreDiscoverWorkspacesAction(cursor: string): Promise<ActionResult<Page<DiscoverWorkspace>>> {
  return apiActionPage<DiscoverWorkspace>("/api/workspaces/discover", cursor);
}

interface InterestInput {
  skills?: string[];
  portfolio_url?: string;
  message?: string;
}

export async function registerWorkspaceInterestAction(workspaceId: string, input?: InterestInput): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/workspaces/${workspaceId}/interest`, input);
  if (result.ok) revalidatePath(ROUTES.WORKSPACES_DISCOVER);
  return result;
}

export async function withdrawWorkspaceInterestAction(workspaceId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/workspaces/${workspaceId}/interest`);
  if (result.ok) revalidatePath(ROUTES.WORKSPACES_DISCOVER);
  return result;
}
