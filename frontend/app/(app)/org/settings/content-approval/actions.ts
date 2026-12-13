"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import { getCurrentOrgId } from "@/lib/server/claims";
import ROUTES from "@/lib/routes";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { ContentApprovalMode, PendingApproval } from "@/lib/content-approval";

const NO_ORG = "No organization selected.";

async function orgPath(suffix: string): Promise<string | null> {
  const orgId = await getCurrentOrgId();
  return orgId ? `/api/orgs/${orgId}${suffix}` : null;
}

export async function saveContentApprovalAction(mode: ContentApprovalMode): Promise<ActionResult> {
  const path = await orgPath("/content-approval");
  if (!path) return { error: NO_ORG };
  const result = await apiAction("PUT", path, { content_approval: mode });
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_CONTENT_APPROVAL);
  return result;
}

async function decide(releaseId: string, verb: "approve" | "reject", comment: string): Promise<ActionResult> {
  const path = await orgPath(`/content/releases/${encodeURIComponent(releaseId)}/${verb}`);
  if (!path) return { error: NO_ORG };
  const result = await apiAction("POST", path, { comment });
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_CONTENT_APPROVAL);
  return result;
}

export async function approveReleaseAction(releaseId: string): Promise<ActionResult> {
  return decide(releaseId, "approve", "");
}

export async function rejectReleaseAction(releaseId: string, comment: string): Promise<ActionResult> {
  return decide(releaseId, "reject", comment);
}

export async function loadMorePendingAction(cursor: string): Promise<ActionResult<Page<PendingApproval>>> {
  const path = await orgPath("/content/approvals/pending");
  if (!path) return { error: NO_ORG };
  return apiActionPage<PendingApproval>(path, cursor);
}
