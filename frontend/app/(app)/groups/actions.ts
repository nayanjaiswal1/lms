"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiUpload, idempotencyHeader } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import { getGroupImportReport, getGroupInvitations } from "@/lib/server/groups";
import type { GroupInvitation, ImportMemberRow, ImportReport } from "@/lib/server/groups";
import { getCurrentOrgId } from "@/lib/server/claims";
import { fetchJob } from "@/lib/jobs/server";
import type { Page } from "@/lib/pagination";
import ROUTES from "@/lib/routes";

interface CreateGroupInput {
  name: string;
  parent_id?: string | null;
  description?: string | null;
  level_label?: string | null;
  starts_at?: string | null;
  ends_at?: string | null;
  mentor_id?: string | null;
}

export async function createGroupAction(input: CreateGroupInput): Promise<ActionResult> {
  const result = await apiAction("POST", "/api/groups", input);
  if (result.ok) revalidatePath(ROUTES.GROUPS);
  return result;
}

// PATCH replaces name, description, level label and dates in one write.
interface UpdateGroupInput {
  name: string;
  description: string | null;
  level_label: string | null;
  starts_at: string | null;
  ends_at: string | null;
}

export async function updateGroupAction(groupId: string, input: UpdateGroupInput): Promise<ActionResult> {
  const result = await apiAction("PATCH", `/api/groups/${groupId}`, input);
  if (result.ok) {
    revalidatePath(ROUTES.GROUPS);
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}

export async function archiveGroupAction(groupId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/groups/${groupId}/archive`);
  if (result.ok) revalidatePath(ROUTES.GROUPS);
  return result;
}

export async function moveGroupAction(groupId: string, parentId: string | null): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/groups/${groupId}/parent`, { parent_id: parentId });
  if (result.ok) {
    revalidatePath(ROUTES.GROUPS);
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}

export async function addGroupMembersAction(groupId: string, userIds: string[]): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/groups/${groupId}/members`, { user_ids: userIds });
  if (result.ok) {
    revalidatePath(ROUTES.GROUPS);
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}

export async function removeGroupMemberAction(groupId: string, userId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/groups/${groupId}/members/${userId}`);
  if (result.ok) {
    revalidatePath(ROUTES.GROUPS);
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}

// ─── Bulk student import ────────────────────────────────────────────────────

export async function importParseAction(
  groupId: string,
  formData: FormData,
): Promise<ActionResult<{ rows: ImportMemberRow[] }>> {
  return apiUpload<{ rows: ImportMemberRow[] }>(`/api/groups/${groupId}/import/parse`, formData);
}

export async function importValidateAction(
  groupId: string,
  rows: ImportMemberRow[],
): Promise<ActionResult<{ rows: ImportMemberRow[] }>> {
  return apiAction("POST", `/api/groups/${groupId}/import/validate`, { rows });
}

interface ConfirmImportInput {
  rows: ImportMemberRow[];
  course_ids: string[];
  mentor_ids: string[];
  locked_fields: string[];
}

export async function confirmImportAction(
  groupId: string,
  input: ConfirmImportInput,
  idempotencyKey: string,
): Promise<ActionResult<{ job_id: string }>> {
  const result = await apiAction<{ job_id: string }>(
    "POST",
    `/api/groups/${groupId}/import/confirm`,
    input,
    idempotencyHeader(idempotencyKey),
  );
  if (result.ok) {
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}

export interface ImportJobStatus {
  status: string;
  lastError: string | null;
  isTerminal: boolean;
  report: ImportReport | null;
}

const TERMINAL_JOB_STATUSES = ["success", "failed", "dead", "cancelled"];

// getImportJobStatusAction lets the bulk-import dialog check on a running
// job without a full page navigation — the wizard fetches this once up
// front (server-rendered) and again on demand via a "Check status" click.
export async function getImportJobStatusAction(groupId: string, jobId: string): Promise<ActionResult<ImportJobStatus>> {
  const orgId = await getCurrentOrgId();
  if (!orgId) return { error: "Session expired." };
  try {
    const detail = await fetchJob(orgId, jobId);
    const isTerminal = TERMINAL_JOB_STATUSES.includes(detail.job.status);
    const report = isTerminal ? await getGroupImportReport(groupId).catch(() => null) : null;
    return { ok: true, data: { status: detail.job.status, lastError: detail.job.last_error, isTerminal, report } };
  } catch {
    return { error: "Could not load import status." };
  }
}

// ─── Group invitations ──────────────────────────────────────────────────────

// listGroupInvitationsAction loads the next (older) page of the invite history dialog.
export async function listGroupInvitationsAction(groupId: string, cursor: string): Promise<ActionResult<Page<GroupInvitation>>> {
  try {
    return { ok: true, data: await getGroupInvitations(groupId, cursor) };
  } catch {
    return { error: "Could not load older invitations." };
  }
}

export async function resendGroupInvitationAction(groupId: string, invitationId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/groups/${groupId}/invitations/${invitationId}/resend`);
  if (result.ok) revalidatePath(ROUTES.group(groupId));
  return result;
}

export async function revokeGroupInvitationAction(groupId: string, invitationId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/groups/${groupId}/invitations/${invitationId}`);
  if (result.ok) revalidatePath(ROUTES.group(groupId));
  return result;
}

// ─── Classroom Test Assessment Engine ───────────────────────────────────────

interface EnterOfflineTestScoresInput {
  test_name: string;
  test_date: string; // YYYY-MM-DD
  max_score: number;
  scores: { user_id: string; score: number }[];
  // Reusable template (see createTestTemplateAction) this test was created
  // from, if the teacher picked one — purely informational, doesn't change
  // test_name/max_score, which are still sent explicitly above.
  template_id?: string;
}

export async function enterOfflineTestScoresAction(
  groupId: string,
  input: EnterOfflineTestScoresInput,
): Promise<ActionResult<{ test_id: string }>> {
  const result = await apiAction<{ test_id: string }>("POST", `/api/groups/${groupId}/offline-tests`, input);
  if (result.ok) revalidatePath(`${ROUTES.groupTab(groupId, "tests")}`);
  return result;
}

interface CreateTestTemplateInput {
  name: string;
  max_score: number;
}

export async function createTestTemplateAction(
  input: CreateTestTemplateInput,
): Promise<ActionResult<{ id: string }>> {
  return apiAction<{ id: string }>("POST", "/api/test-templates", input);
}

export async function updateOfflineTestScoreAction(
  groupId: string,
  testId: string,
  userId: string,
  score: number,
): Promise<ActionResult> {
  const result = await apiAction(
    "PATCH",
    `/api/groups/${groupId}/offline-tests/${testId}/scores/${userId}`,
    { score },
  );
  if (result.ok) revalidatePath(`${ROUTES.groupTab(groupId, "tests")}/${testId}`);
  return result;
}
