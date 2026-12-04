import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import type {
  Interest,
  InterestStatus,
  Member,
  OnboardingStep,
  Page,
  ProjectDetail,
  ProjectSummary,
  PublicProject,
  RequirementView,
  Track,
} from "@/lib/workspace/types";

export async function listWorkspaces(cursor?: string, limit?: number, projectId?: string): Promise<Page<ProjectSummary>> {
  const params = new URLSearchParams();
  if (cursor) params.set("cursor", cursor);
  if (limit) params.set("limit", String(limit));
  if (projectId) params.set("assignment_id", projectId);
  const qs = params.toString();
  return apiGet<Page<ProjectSummary>>(`/api/workspaces${qs ? `?${qs}` : ""}`);
}

export async function listProjectWorkspaces(projectId: string): Promise<Page<ProjectSummary>> {
  return listWorkspaces(undefined, undefined, projectId);
}

export async function listMyWorkspaceInvitations(): Promise<ProjectSummary[]> {
  return apiGet<ProjectSummary[]>(`/api/workspaces/invitations`);
}

export async function getWorkspace(workspaceId: string): Promise<ProjectDetail> {
  return apiGet<ProjectDetail>(`/api/workspaces/${workspaceId}`);
}

export async function getWorkspaceRequirement(workspaceId: string): Promise<RequirementView> {
  return apiGet<RequirementView>(`/api/workspaces/${workspaceId}/requirement`);
}

export async function listWorkspaceInterests(
  workspaceId: string,
  status?: InterestStatus,
  cursor?: string,
  limit?: number,
): Promise<Page<Interest>> {
  const params = new URLSearchParams();
  if (status) params.set("status", status);
  if (cursor) params.set("cursor", cursor);
  if (limit) params.set("limit", String(limit));
  const qs = params.toString();
  return apiGet<Page<Interest>>(`/api/workspaces/${workspaceId}/interests${qs ? `?${qs}` : ""}`);
}

export async function listWorkspaceMembers(workspaceId: string): Promise<Member[]> {
  return apiGet<Member[]>(`/api/workspaces/${workspaceId}/members`);
}

export async function listWorkspaceTracks(workspaceId: string): Promise<Track[]> {
  return apiGet<Track[]>(`/api/workspaces/${workspaceId}/tracks`);
}

export async function listWorkspaceOnboarding(workspaceId: string): Promise<OnboardingStep[]> {
  return apiGet<OnboardingStep[]>(`/api/workspaces/${workspaceId}/onboarding`);
}

export async function getPublicWorkspace(shareToken: string): Promise<PublicProject> {
  return apiGetPublic<PublicProject>(`/api/public/workspaces/${shareToken}`, { revalidate: 0 });
}
