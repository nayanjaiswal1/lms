import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import type { GroupAccess } from "@/lib/server/groups";

export type GroupTabKey =
  | "members"
  | "courses"
  | "progress"
  | "analytics"
  | "tests"
  | "chat"
  | "homework"
  | "grades"
  | "admissions"
  | "mentoring"
  | "import"
  | "projects";

interface TabRule {
  key: GroupTabKey;
  feature?: string;
  permission?: string;
  attached?: boolean;
  managed?: boolean;
}

const TAB_RULES: readonly TabRule[] = [
  { key: "members" },
  { key: "courses", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES },
  { key: "progress", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
  { key: "analytics", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
  { key: "tests", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
  { key: "homework", attached: true, permission: PERMISSIONS.GROUPS.MANAGE },
  { key: "grades", attached: true, permission: PERMISSIONS.GROUPS.MANAGE },
  { key: "admissions", managed: true },
  { key: "chat", attached: true, permission: PERMISSIONS.MESSAGING.MODERATE },
  { key: "mentoring", feature: FEATURES.SESSION_BOOKING, permission: PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING },
  { key: "import", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.GROUPS.MANAGE },
  { key: "projects", feature: FEATURES.GITLAB_INTEGRATION, permission: PERMISSIONS.PROJECTS.MANAGE },
];

export function groupTabs(
  perms: ReadonlySet<string>,
  features: readonly string[],
  access: GroupAccess,
): GroupTabKey[] {
  return TAB_RULES.filter((rule) => {
    if (rule.feature && !features.includes(rule.feature)) return false;
    if (rule.managed) return canManageGroup(access);
    if (rule.attached && access !== "none") return true;
    return !rule.permission || perms.has(rule.permission);
  }).map((rule) => rule.key);
}

export function canManageGroup(access: GroupAccess): boolean {
  return access === "manager" || access === "head";
}

export function canOpenProjects(perms: ReadonlySet<string>, features: readonly string[]): boolean {
  return groupTabs(perms, features, "none").includes("projects");
}
