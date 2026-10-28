import "server-only";

import { notFound, redirect } from "next/navigation";

import { apiGet, BackendUnavailableError } from "@/lib/server/api";
import { requireAccess } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { FEATURES } from "@/lib/features";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import type { GroupMember } from "@/lib/server/groups";
import ROUTES from "@/lib/routes";
import type {
  AssignmentBurndownView,
  AssignmentDashboardView,
  AssignmentLeaderboardView,
  AssignmentOwnershipView,
  DesignProposalView,
  OriginalityReportView,
  ProjectAssignment,
  ProjectCheckpointWithSubmissions,
  ProjectTeam,
} from "@/lib/workspace/project-types";

const BASE = "/api/group-projects";

// Org-wide list (mentors see their subtree only); groupId narrows to one group's subtree.
export async function getProjects(groupId?: string): Promise<ProjectAssignment[]> {
  return apiGet<ProjectAssignment[]>(groupId ? `/api/groups/${groupId}/projects` : BASE);
}

export async function getProject(projectId: string): Promise<ProjectAssignment> {
  return apiGet<ProjectAssignment>(`${BASE}/${projectId}`);
}

// Detail pages: only a missing/forbidden project is a 404; an outage must reach error.tsx.
export async function getProjectOr404(projectId: string): Promise<ProjectAssignment> {
  try {
    return await getProject(projectId);
  } catch (err) {
    if (err instanceof BackendUnavailableError) throw err;
    notFound();
  }
}

export async function getProjectTeams(projectId: string): Promise<ProjectTeam[]> {
  return apiGet<ProjectTeam[]>(`${BASE}/${projectId}/teams`);
}

// Each team row embeds its member roster and activity feed.
export async function getProjectDashboard(projectId: string): Promise<AssignmentDashboardView> {
  return apiGet<AssignmentDashboardView>(`${BASE}/${projectId}/dashboard`);
}

export async function getProjectBurndown(projectId: string): Promise<AssignmentBurndownView> {
  return apiGet<AssignmentBurndownView>(`${BASE}/${projectId}/burndown`);
}

export async function getProjectOwnership(projectId: string): Promise<AssignmentOwnershipView> {
  return apiGet<AssignmentOwnershipView>(`${BASE}/${projectId}/ownership`);
}

export async function getProjectLeaderboard(projectId: string): Promise<AssignmentLeaderboardView> {
  return apiGet<AssignmentLeaderboardView>(`${BASE}/${projectId}/leaderboard`);
}

// Each checkpoint row embeds every team's submission against it.
export async function getProjectCheckpoints(projectId: string): Promise<ProjectCheckpointWithSubmissions[]> {
  return apiGet<ProjectCheckpointWithSubmissions[]>(`${BASE}/${projectId}/checkpoints`);
}

export async function getProjectOriginalityReports(projectId: string): Promise<OriginalityReportView[]> {
  return apiGet<OriginalityReportView[]>(`${BASE}/${projectId}/originality`);
}

// Staff-only — every team's proposals against one checkpoint.
export async function listAllDesignProposals(checkpointId: string): Promise<DesignProposalView[]> {
  return apiGet<DesignProposalView[]>(`${BASE}/checkpoints/${checkpointId}/proposals`);
}

// Shared page guard: GitLab integration on, and the viewer holds projects.manage.
export async function requireProjectsAccess(): Promise<void> {
  await requireAccess(FEATURES.GITLAB_INTEGRATION);
  const permissions = await getMyPermissions();
  if (!permissions.includes(PERMISSIONS.PROJECTS.MANAGE)) redirect(ROUTES.WORKSPACES);
}

// Students of one group (group access, not assessments.view_results), used as the team roster.
export async function getGroupStudents(groupId: string): Promise<GroupMember[]> {
  const data = await apiGet<{ members: GroupMember[] }>(`/api/groups/${groupId}/members?role=student`);
  return data.members ?? [];
}

// GET /api/gitlab/org-config 404s for an org that has never set a policy;
// normalized to the column's own default.
export async function getAllowInstallationOverride(): Promise<boolean> {
  try {
    const cfg = await apiGet<{ allow_project_override: boolean }>("/api/gitlab/org-config");
    return cfg.allow_project_override;
  } catch {
    return true;
  }
}
