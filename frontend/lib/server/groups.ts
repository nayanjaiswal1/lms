import "server-only";

import { cache } from "react";
import { apiGet } from "@/lib/server/api";
import { withCursor, type Page } from "@/lib/pagination";

export type GroupAccess = "manager" | "mentor" | "member" | "none";

export interface Group {
  id: string;
  org_id: string;
  parent_id: string | null;
  parent_name?: string | null; // omitted by the API when the group has no parent (Go `omitempty`)
  name: string;
  slug: string;
  description: string | null;
  level_label: string | null;
  image_url: string | null;
  starts_at: string | null;
  ends_at: string | null;
  status: string;
  created_by: string;
  created_at: string;
  updated_at: string;
  lead_mentor_id: string | null;
  member_count: number;
  mentor_count: number;
  child_count: number;
  unresolved_count: number;
  access: GroupAccess;
}

export interface GroupMember {
  user_id: string;
  name: string;
  email: string;
  role: "student" | "mentor";
  is_lead: boolean;
  added_at: string;
}

export interface GroupInvitation {
  id: string;
  email: string;
  invited_at: string;
  expires_at: string;
  accepted_at: string | null;
  declined_at: string | null;
  resent_at: string | null;
  import_job_id: string | null;
}

interface GroupCourse {
  course_id: string;
  title: string;
  slug: string;
  difficulty: string;
  assigned_at: string;
}

export type MemberStatus = "on_track" | "needs_support" | "not_engaged";

export interface MemberProgress {
  user_id: string;
  name: string;
  email: string;
  courses_enrolled: number;
  courses_completed: number;
  tests_passed: number;
  avg_hints: number;
  xp_total: number;
  last_active_at: string | null;
  status: MemberStatus;
}

export interface ClassHealth {
  total_students: number;
  on_track_pct: number;
  needs_support_pct: number;
  not_engaged_pct: number;
}

export type MasteryStatus = "mastered" | "needs_practice" | "needs_review" | "insufficient_data";

export interface ChapterMasteryCell {
  user_id: string;
  user_name: string;
  section_id: string;
  section_title: string;
  avg_hints: number | null;
  status: MasteryStatus;
}

export interface ChapterHintStat {
  section_id: string;
  section_title: string;
  avg_hints: number;
  student_count: number;
}

interface BlockerBucket {
  category: string;
  count: number;
}

export interface BlockersBreakdown {
  buckets: BlockerBucket[];
  estimated: boolean;
}

export interface EngagementPoint {
  user_id: string;
  user_name: string;
  days_active: number;
  problems_solved: number;
}

export interface GroupAnalytics {
  health: ClassHealth;
  roster: MemberProgress[];
  chapter_mastery: ChapterMasteryCell[];
  chapter_hint_ranking: ChapterHintStat[];
  blockers: BlockersBreakdown;
  engagement: EngagementPoint[];
}

export type ImportRowStatus =
  | "new"
  | "existing_active"
  | "pending_invite"
  | "duplicate_in_file"
  | "invalid";

export interface ImportMemberRow {
  full_name: string;
  email: string;
  roll_number?: string;
  phone_number?: string;
  department?: string;
  other_fields?: Record<string, string>;
  status: ImportRowStatus;
  errors?: string[];
}

interface FailedImportRow {
  email: string;
  full_name: string;
  error_message: string;
}

export interface ImportReport {
  counts: Record<string, number>;
  failed_rows: FailedImportRow[];
}

export async function getGroupImportReport(groupId: string): Promise<ImportReport> {
  return apiGet<ImportReport>(`/api/groups/${groupId}/import/report`);
}

export async function getGroups(): Promise<Group[]> {
  const data = await apiGet<{ groups: Group[] }>("/api/groups");
  return data.groups ?? [];
}

export async function getMyGroups(): Promise<Group[]> {
  try {
    const data = await apiGet<{ groups: Group[] }>("/api/my/groups");
    return data.groups ?? [];
  } catch {
    return [];
  }
}

interface GroupRoster {
  group: Group;
  members: GroupMember[];
  mentors: GroupMember[];
}

// One call returns the group with its students and mentors, so the detail
// layout and members tab share a single (request-memoised) fetch.
export const getGroupRoster = cache(async (groupId: string): Promise<GroupRoster> => {
  const data = await apiGet<{ group: Group; members: GroupMember[]; mentors: GroupMember[] }>(
    `/api/groups/${groupId}`,
  );
  return { group: data.group, members: data.members ?? [], mentors: data.mentors ?? [] };
});

export async function getGroup(groupId: string): Promise<Group> {
  return (await getGroupRoster(groupId)).group;
}

export async function getGroupMembers(groupId: string): Promise<GroupMember[]> {
  return (await getGroupRoster(groupId)).members;
}

export async function getGroupInvitations(groupId: string, cursor?: string): Promise<Page<GroupInvitation>> {
  return apiGet<Page<GroupInvitation>>(withCursor(`/api/groups/${groupId}/invitations`, cursor));
}

export async function getGroupCourses(groupId: string): Promise<GroupCourse[]> {
  const data = await apiGet<{ courses: GroupCourse[] }>(`/api/groups/${groupId}/courses`);
  return data.courses ?? [];
}

export async function getGroupProgress(groupId: string): Promise<MemberProgress[]> {
  const data = await apiGet<{ progress: MemberProgress[] }>(`/api/groups/${groupId}/progress`);
  return data.progress ?? [];
}

export async function getGroupAnalytics(groupId: string): Promise<GroupAnalytics> {
  return apiGet<GroupAnalytics>(`/api/groups/${groupId}/analytics`);
}

interface OfflineTestSummary {
  test_id: string;
  test_name: string;
  test_date: string;
  max_score: number;
  student_count: number;
  avg_score: number;
}

interface OfflineTestScoreRow {
  user_id: string;
  user_name: string;
  email: string;
  score: number;
}

interface OfflineTestDetail {
  test_id: string;
  test_name: string;
  test_date: string;
  max_score: number;
  scores: OfflineTestScoreRow[];
}

export async function listOfflineTests(groupId: string): Promise<OfflineTestSummary[]> {
  const data = await apiGet<{ tests: OfflineTestSummary[] }>(`/api/groups/${groupId}/offline-tests`);
  return data.tests ?? [];
}

export async function getOfflineTest(groupId: string, testId: string): Promise<OfflineTestDetail> {
  return apiGet<OfflineTestDetail>(`/api/groups/${groupId}/offline-tests/${testId}`);
}

// A saved offline-test name + default max score, reusable across groups
// instead of retyping the same pair every time (the "Enter Scores" form's
// "use existing template" dropdown).
export interface TestTemplate {
  id: string;
  org_id: string;
  name: string;
  max_score: number;
  created_by: string;
  created_at: string;
}

export async function listTestTemplates(): Promise<TestTemplate[]> {
  const data = await apiGet<{ templates: TestTemplate[] }>("/api/test-templates");
  return data.templates ?? [];
}

export interface OrgMemberSummary {
  user_id: string;
  name: string;
  email: string;
  role: string;
}

export async function getOrgMembersAll(orgId: string): Promise<OrgMemberSummary[]> {
  try {
    const data = await apiGet<{ members: OrgMemberSummary[] }>(`/api/orgs/${orgId}/members`);
    return data?.members ?? [];
  } catch {
    return [];
  }
}

export interface GroupNode extends Group {
  children: GroupNode[];
}

// buildGroupTree assembles the flat list GET /api/groups returns into a tree
// (a group whose parent is not in the list becomes a root), shared by the hub
// and the leaderboard scope picker so both walk the same structure.
export function buildGroupTree(flat: Group[]): GroupNode[] {
  const nodes = new Map<string, GroupNode>();
  for (const g of flat) nodes.set(g.id, { ...g, children: [] });

  const roots: GroupNode[] = [];
  for (const node of nodes.values()) {
    const parent = node.parent_id ? nodes.get(node.parent_id) : undefined;
    if (parent) parent.children.push(node);
    else roots.push(node);
  }
  return roots;
}

export interface GroupOption {
  id: string;
  label: string; // breadcrumb, e.g. "Class 10 / Section A"
}

// flattenGroupOptions walks the tree depth-first and produces breadcrumb
// labels, because a plain name list is ambiguous once two groups share a name
// under different parents.
export function flattenGroupOptions(roots: GroupNode[], prefix = ""): GroupOption[] {
  return roots.flatMap((node) => {
    const label = prefix ? `${prefix} / ${node.name}` : node.name;
    return [{ id: node.id, label }, ...flattenGroupOptions(node.children, label)];
  });
}
