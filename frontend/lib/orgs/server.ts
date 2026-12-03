import "server-only";

import type { Member, OrgDataExport, OrgRetention } from "@/lib/orgs/types";
import type { OrgUsage } from "@/lib/orgs/usage";
import { fetchAllPages, type Page } from "@/lib/pagination";
import type {
  Assignment,
  AssignmentOptions,
  AssignmentRecipient,
  MyAssignment,
} from "@/lib/orgs/assignments";
import {
  reportQuery,
  type CourseFunnel,
  type LearnerRow,
  type ReportFilters,
  type ReportOptions,
} from "@/lib/orgs/reports";
import { apiGet, apiGetPage } from "@/lib/server/api";
import { getBootstrap } from "@/lib/server/bootstrap";
import type {
  OrgSummary,
  OnboardingState,
  MemberPage,
  InvitePage,
  AuditLogPage,
  Domain,
  OrgAuthConfig,
  OrgSecurityPolicy,
  OrgAIConnectorConfig,
  ScimConfig,
} from "@/lib/orgs/types";

export async function getMyOrgs(): Promise<OrgSummary[]> {
  return apiGet<OrgSummary[]>("/api/orgs/me");
}

/** The current session's org_type, or null if unset/unauthenticated — feeds TerminologyProvider. */
export async function getCurrentOrgType(): Promise<string | null> {
  return (await getBootstrap()).org?.org_type ?? null;
}

interface OrgBranding {
  name: string | null;
  logo_url: string | null;
}

/** The current org's white-label name/logo override, or nulls if unset/unauthenticated — feeds BrandingProvider. */
export async function getCurrentOrgBranding(): Promise<OrgBranding> {
  const org = (await getBootstrap()).org;
  return { name: org?.name ?? null, logo_url: org?.logo_url ?? null };
}

export async function getOnboardingState(orgId: string): Promise<OnboardingState> {
  return apiGet<OnboardingState>(`/api/orgs/${orgId}/onboarding`);
}

export async function getAllOrgMembers(orgId: string): Promise<Member[]> {
  return fetchAllPages(async (path) => {
    const page = await apiGet<MemberPage>(path);
    return { items: page.members, next_cursor: page.next_cursor };
  }, `/api/orgs/${orgId}/members`);
}

export async function getOrgInvites(
  orgId: string,
  cursor?: string,
): Promise<InvitePage> {
  const params = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiGet<InvitePage>(`/api/orgs/${orgId}/invites${params}`);
}

export async function getAuditLogs(offset: number, limit: number): Promise<AuditLogPage> {
  return apiGet<AuditLogPage>(`/api/admin/rbac/audit?limit=${limit}&offset=${offset}`);
}

export async function getOrgDomains(orgId: string): Promise<Domain[]> {
  return apiGet<Domain[]>(`/api/orgs/${orgId}/domains`);
}

export async function getOrgAuthConfig(orgId: string): Promise<OrgAuthConfig> {
  return apiGet<OrgAuthConfig>(`/api/orgs/${orgId}/auth-config`);
}

export async function getOrgSecurityPolicy(orgId: string): Promise<OrgSecurityPolicy> {
  return apiGet<OrgSecurityPolicy>(`/api/orgs/${orgId}/auth-policy`);
}

export async function getScimConfig(): Promise<ScimConfig> {
  return apiGet<ScimConfig>("/api/org/scim");
}

export async function getOrgAIConnectorConfig(orgId: string): Promise<OrgAIConnectorConfig> {
  return apiGet<OrgAIConnectorConfig>(`/api/orgs/${orgId}/ai-connector-config`);
}

/** The org's plan and usage against each plan limit, or null when the caller cannot see it. */
export async function getOrgUsage(): Promise<OrgUsage | null> {
  try {
    return await apiGet<OrgUsage>("/api/org/usage");
  } catch {
    return null;
  }
}

/** One keyset page of the org's learner progress table. */
export async function getLearnerReport(filters: ReportFilters): Promise<Page<LearnerRow>> {
  return apiGet<Page<LearnerRow>>(`/api/org/reports/learners${reportQuery(filters)}`);
}

/** The group and course pickers of the learner report. */
export async function getReportOptions(): Promise<ReportOptions> {
  return apiGet<ReportOptions>("/api/org/reports/options");
}

export async function getCourseFunnel(courseId: string): Promise<CourseFunnel> {
  return apiGet<CourseFunnel>(`/api/org/reports/courses/${encodeURIComponent(courseId)}/funnel`);
}

/** One keyset page of the org's course and path assignments with their progress totals. */
export async function getAssignments(cursor?: string): Promise<Page<Assignment>> {
  return apiGetPage<Assignment>("/api/org/assignments", cursor);
}

export async function getAssignment(id: string): Promise<Assignment> {
  return apiGet<Assignment>(`/api/org/assignments/${encodeURIComponent(id)}`);
}

export async function getAssignmentRecipients(id: string, cursor?: string): Promise<Page<AssignmentRecipient>> {
  return apiGetPage<AssignmentRecipient>(`/api/org/assignments/${encodeURIComponent(id)}/recipients`, cursor);
}

/** The group, member, course and path pickers of the assign form. */
export async function getAssignmentOptions(): Promise<AssignmentOptions> {
  return apiGet<AssignmentOptions>("/api/org/assignments/options");
}

/** The signed-in learner's open assignments, soonest due first. */
export async function getMyAssignments(): Promise<MyAssignment[]> {
  return apiGet<MyAssignment[]>("/api/me/assignments");
}

/** The org's most recent data exports, newest first. */
export async function getOrgDataExports(): Promise<OrgDataExport[]> {
  return apiGet<OrgDataExport[]>("/api/org/data/exports");
}

export async function getOrgRetention(): Promise<OrgRetention> {
  return apiGet<OrgRetention>("/api/org/data/retention");
}
