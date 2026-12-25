import "server-only";

import type { Member, OrgDataExport, OrgRetention } from "@/lib/orgs/types";
import type { WebhookDelivery, WebhookList } from "@/lib/orgs/webhooks";
import type { OrgUsage } from "@/lib/orgs/usage";
import { fetchAllPages, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import type {
  Assignment,
  AssignmentOptions,
  AssignmentRecipient,
  MyAssignment,
} from "@/lib/orgs/assignments";
import {
  reportQuery,
  type CourseFunnel,
  type Engagement,
  type LearnerRow,
  type Performance,
  type ReportFilters,
  type ReportOptions,
  type SkillFilters,
  type SkillPage,
} from "@/lib/orgs/reports";
import { apiGet, apiGetPage } from "@/lib/server/api";
import { getBootstrap } from "@/lib/server/bootstrap";
import type {
  OnboardingState,
  MemberPage,
  InvitePage,
  AuditLogPage,
  Domain,
  OrgAuthConfig,
  OrgSecurityPolicy, OrgSSO,
  OrgAIConnectorConfig,
  ScimConfig,
} from "@/lib/orgs/types";

export async function getCurrentOrgType(): Promise<string | null> {
  return (await getBootstrap()).org?.org_type ?? null;
}

interface OrgBranding {
  name: string | null;
  logo_url: string | null;
}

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

export interface AuditLogFilters {
  action?: string;
  actor_id?: string;
}

export async function getAuditLogs(offset: number, limit: number, filters: AuditLogFilters = {}): Promise<AuditLogPage> {
  const qs = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  if (filters.action) qs.set("action", filters.action);
  if (filters.actor_id) qs.set("actor_id", filters.actor_id);
  return apiGet<AuditLogPage>(`/api/admin/rbac/audit?${qs}`);
}

export async function getAuditLogActions(): Promise<string[]> {
  const data = await apiGet<{ actions: string[] }>("/api/admin/rbac/audit/actions");
  return data.actions ?? [];
}

export async function getOrgDomains(orgId: string): Promise<Domain[]> {
  return apiGet<Domain[]>(`/api/orgs/${orgId}/domains`);
}

export async function getOrgAuthConfig(orgId: string): Promise<OrgAuthConfig> {
  return apiGet<OrgAuthConfig>(`/api/orgs/${orgId}/auth-config`);
}

export const getOrgSSO = (orgId: string): Promise<OrgSSO> => apiGet<OrgSSO>(`/api/orgs/${orgId}/sso`);

export async function getOrgSecurityPolicy(orgId: string): Promise<OrgSecurityPolicy> {
  return apiGet<OrgSecurityPolicy>(`/api/orgs/${orgId}/auth-policy`);
}

export async function getScimConfig(): Promise<ScimConfig> {
  return apiGet<ScimConfig>("/api/org/scim");
}

export async function getOrgAIConnectorConfig(orgId: string): Promise<OrgAIConnectorConfig> {
  return apiGet<OrgAIConnectorConfig>(`/api/orgs/${orgId}/ai-connector-config`);
}

export async function getOrgUsage(): Promise<OrgUsage | null> {
  try {
    return await apiGet<OrgUsage>("/api/org/usage");
  } catch {
    return null;
  }
}

export async function getLearnerReport(filters: ReportFilters): Promise<Page<LearnerRow>> {
  return apiGet<Page<LearnerRow>>(`/api/org/reports/learners${reportQuery(filters)}`);
}

export async function getEngagement(days: number): Promise<Engagement> {
  return apiGet<Engagement>(`/api/org/reports/engagement?days=${days}`);
}

export async function getPerformance(days: number): Promise<Performance> {
  return apiGet<Performance>(`/api/org/reports/performance?days=${days}`);
}

export async function getOrgSkills(filters: SkillFilters): Promise<SkillPage> {
  return apiGet<SkillPage>(`/api/org/reports/skills${reportQuery(filters)}`);
}

export async function getMySkills(filters: SkillFilters): Promise<SkillPage> {
  return apiGet<SkillPage>(`/api/me/skill-progress${reportQuery(filters)}`);
}

export async function getReportOptions(): Promise<ReportOptions> {
  return apiGet<ReportOptions>("/api/org/reports/options");
}

export async function getCourseFunnel(courseId: string): Promise<CourseFunnel> {
  return apiGet<CourseFunnel>(`/api/org/reports/courses/${encodeURIComponent(courseId)}/funnel`);
}

export async function getAssignments(cursor?: string): Promise<Page<Assignment>> {
  return apiGetPage<Assignment>("/api/org/assignments", cursor);
}

export async function getAssignment(id: string): Promise<Assignment> {
  return apiGet<Assignment>(`/api/org/assignments/${encodeURIComponent(id)}`);
}

export async function getAssignmentRecipients(id: string, cursor?: string): Promise<Page<AssignmentRecipient>> {
  return apiGetPage<AssignmentRecipient>(`/api/org/assignments/${encodeURIComponent(id)}/recipients`, cursor);
}

export async function getAssignmentOptions(): Promise<AssignmentOptions> {
  return apiGet<AssignmentOptions>("/api/org/assignments/options");
}

export async function getMyAssignments(): Promise<MyAssignment[]> {
  return apiGet<MyAssignment[]>("/api/me/assignments");
}

export async function getOrgDataExports(): Promise<OrgDataExport[]> {
  return apiGet<OrgDataExport[]>("/api/org/data/exports");
}

export async function getWebhooks(): Promise<WebhookList> {
  return apiGet<WebhookList>("/api/org/webhooks");
}

export async function getWebhookDeliveries(id: string): Promise<Page<WebhookDelivery>> {
  return apiGetPage<WebhookDelivery>(`/api/org/webhooks/${encodeURIComponent(id)}/deliveries`);
}

export async function getOrgRetention(): Promise<OrgRetention> {
  return apiGet<OrgRetention>("/api/org/data/retention");
}
