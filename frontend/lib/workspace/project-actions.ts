"use server";

import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type {
  ProjectAssignment,
  ProjectCheckpoint,
  ProjectDesignProposal,
  ProjectOriginalityReport,
  ProjectTeamCheckpoint,
} from "@/lib/workspace/project-types";

const BASE = "/api/group-projects";

// Project pages live under /groups/[groupId]/projects/[projectId]; actions only
// know the project id, so every project page is revalidated.
const refreshProject = () => revalidatePath("/groups/[groupId]/projects/[projectId]/[[...tab]]", "page");
const refreshProjectLists = () => {
  revalidatePath(ROUTES.GROUP_PROJECTS);
  revalidatePath("/groups/[groupId]/projects", "page");
};

// ─── Projects ────────────────────────────────────────────────────────────────

interface CreateProjectInput {
  title: string;
  slug: string;
  description?: string;
  template_project_path: string;
  // Pins the project to one of the org's GitLab pool entries; omit to follow
  // the org default.
  installation_id?: string;
  visibility: "private" | "internal";
  required_approvals: number;
  protect_default_branch: boolean;
  default_branch: string;
  starts_at: string | null;
  due_at: string | null;
}

export async function createProjectAction(groupId: string, input: CreateProjectInput): Promise<ActionResult<{ id: string }>> {
  const result = await apiAction<ProjectAssignment>("POST", `/api/groups/${groupId}/projects`, input);
  if (!result.ok || !result.data) return { error: result.error };
  refreshProjectLists();
  return { ok: true, data: { id: result.data.id } };
}

interface UpdateProjectInput {
  title?: string;
  description?: string | null;
  visibility?: "private" | "internal";
  required_approvals?: number;
  protect_default_branch?: boolean;
  default_branch?: string;
  starts_at?: string | null;
  due_at?: string | null;
}

export async function updateProjectAction(projectId: string, input: UpdateProjectInput): Promise<ActionResult> {
  const result = await apiAction("PATCH", `${BASE}/${projectId}`, input);
  if (result.ok) {
    refreshProjectLists();
    refreshProject();
  }
  return result;
}

// Pins (installationId set) or clears (null → org default) the GitLab pool
// entry; separate from updateProjectAction because PATCH can't express "clear".
export async function setProjectInstallationAction(projectId: string, installationId: string | null): Promise<ActionResult<ProjectAssignment>> {
  const result = await apiAction<ProjectAssignment>("PUT", `${BASE}/${projectId}/installation`, { installation_id: installationId });
  if (result.ok) refreshProject();
  return result;
}

export async function deleteProjectAction(projectId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `${BASE}/${projectId}`);
  if (result.ok) refreshProjectLists();
  return result;
}

export async function publishProjectAction(projectId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `${BASE}/${projectId}/publish`);
  if (result.ok) refreshProject();
  return result;
}

// Creates a team workspace inside the project.
export async function createProjectWorkspaceAction(
  projectId: string,
  input: { title: string; member_user_ids: string[] },
): Promise<ActionResult<{ id: string }>> {
  const result = await apiAction<{ id: string }>("POST", `${BASE}/${projectId}/workspaces`, input);
  if (result.ok) refreshProject();
  return result;
}

// ─── Teams ───────────────────────────────────────────────────────────────────

export async function reprovisionProjectTeamAction(teamId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `${BASE}/teams/${teamId}/reprovision`);
  if (result.ok) refreshProject();
  return result;
}

// ─── Checkpoints (staff) ─────────────────────────────────────────────────────

interface CheckpointInput {
  title: string;
  description?: string | null;
  position: number;
  due_at: string | null;
  weight: number;
  requires_mr: boolean;
  requires_ci_pass: boolean;
  kind?: string;
}

export async function createProjectCheckpointAction(projectId: string, input: CheckpointInput): Promise<ActionResult<ProjectCheckpoint>> {
  const result = await apiAction<ProjectCheckpoint>("POST", `${BASE}/${projectId}/checkpoints`, input);
  if (result.ok) refreshProject();
  return result;
}

export async function updateProjectCheckpointAction(
  checkpointId: string,
  input: Partial<CheckpointInput>,
): Promise<ActionResult<ProjectCheckpoint>> {
  const result = await apiAction<ProjectCheckpoint>("PATCH", `${BASE}/checkpoints/${checkpointId}`, input);
  if (result.ok) refreshProject();
  return result;
}

export async function deleteProjectCheckpointAction(checkpointId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `${BASE}/checkpoints/${checkpointId}`);
  if (result.ok) refreshProject();
  return result;
}

// ─── Submissions & peer review (staff) ──────────────────────────────────────

export async function gradeProjectSubmissionAction(
  checkpointId: string,
  teamId: string,
  input: { score: number; feedback: string | null },
): Promise<ActionResult<ProjectTeamCheckpoint>> {
  const result = await apiAction<ProjectTeamCheckpoint>("PATCH", `${BASE}/checkpoints/${checkpointId}/submissions/${teamId}/grade`, input);
  if (result.ok) refreshProject();
  return result;
}

export async function mergeProjectSubmissionAction(
  checkpointId: string,
  teamId: string,
): Promise<ActionResult<ProjectTeamCheckpoint>> {
  const result = await apiAction<ProjectTeamCheckpoint>("POST", `${BASE}/checkpoints/${checkpointId}/submissions/${teamId}/merge`);
  if (result.ok) refreshProject();
  return result;
}

export async function commentOnProjectSubmissionAction(
  checkpointId: string,
  teamId: string,
  body: string,
): Promise<ActionResult> {
  const result = await apiAction("POST", `${BASE}/checkpoints/${checkpointId}/submissions/${teamId}/comment`, { body });
  if (result.ok) refreshProject();
  return result;
}

// Staff-only — settles a design/architecture review checkpoint on one team's
// winning proposal.
export async function acceptProjectProposalAction(proposalId: string): Promise<ActionResult<ProjectDesignProposal>> {
  const result = await apiAction<ProjectDesignProposal>("POST", `${BASE}/proposals/${proposalId}/accept`);
  if (result.ok) refreshProject();
  return result;
}

// ─── Originality & template sync ────────────────────────────────────────────

// Enqueues the scan and returns the created "pending" report.
export async function runProjectOriginalityScanAction(projectId: string): Promise<ActionResult<ProjectOriginalityReport>> {
  const result = await apiAction<ProjectOriginalityReport>("POST", `${BASE}/${projectId}/originality`);
  if (result.ok) refreshProject();
  return result;
}

// Fire-and-confirm: MRs land directly on each team's GitLab project.
export async function runProjectTemplateSyncAction(projectId: string): Promise<ActionResult> {
  return apiAction("POST", `${BASE}/${projectId}/template-sync`);
}
