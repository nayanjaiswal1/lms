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
  | "mentoring"
  | "import"
  | "projects";

interface TabRule {
  key: GroupTabKey;
  feature?: string;
  permission?: string;
  // Chat is open to anyone attached to the group (any access level but
  // "none"), or to staff holding the moderation code.
  attached?: boolean;
}

// Order is the order shown. A tab appears only when its feature flag is on and
// the viewer holds its code, mirroring the backend route gates.
const TAB_RULES: readonly TabRule[] = [
  { key: "members" },
  { key: "courses", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES },
  { key: "progress", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
  { key: "analytics", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
  { key: "tests", feature: FEATURES.ASSESSMENTS, permission: PERMISSIONS.ASSESSMENTS.VIEW_RESULTS },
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
    if (rule.attached && access !== "none") return true;
    return !rule.permission || perms.has(rule.permission);
  }).map((rule) => rule.key);
}

// Whether the Projects half of the Groups area is open to this viewer; the
// switcher on /groups and the Projects pages share this one rule.
export function canOpenProjects(perms: ReadonlySet<string>, features: readonly string[]): boolean {
  return groupTabs(perms, features, "none").includes("projects");
}
