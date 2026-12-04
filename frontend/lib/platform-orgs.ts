export const ORG_REASON_MAX = 500;
export const ORG_SEARCH_MAX = 100;
export const ORG_DELETION_GRACE_DAYS = 30;

export const ORG_STATUS_OPTIONS = [
  { value: "active", label: "Active" },
  { value: "onboarding", label: "Onboarding" },
  { value: "pending_verification", label: "Pending verification" },
  { value: "suspended", label: "Suspended" },
  { value: "archived", label: "Pending deletion" },
] as const;

export function orgStatusLabel(status: string): string {
  return ORG_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? status;
}

export function orgStatusVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
  if (status === "active") return "default";
  if (status === "suspended" || status === "archived") return "destructive";
  return "outline";
}

export function isOrgBlocked(status: string): boolean {
  return status === "suspended" || status === "archived";
}

export interface PlatformOrgSummary {
  id: string;
  slug: string;
  name: string;
  status: string;
  tier_id: string;
  tier_name: string;
  member_count: number;
  created_at: string;
  delete_after: string | null;
}

interface PlatformOrgMember {
  user_id: string;
  name: string;
  email: string;
  role: string;
  status: string;
  joined_at: string;
  last_active_at: string | null;
}

export interface PlatformOrgDetail {
  id: string;
  slug: string;
  name: string;
  status: string;
  status_reason: string | null;
  status_changed_at: string | null;
  delete_after: string | null;
  tier_id: string;
  tier_name: string;
  org_type: string | null;
  seat_limit: number | null;
  created_at: string;
  usage: {
    active_members: number;
    active_learners_30d: number;
    courses: number;
    groups: number;
    last_active_at: string | null;
  };
  owners: PlatformOrgMember[];
  members: PlatformOrgMember[];
}
