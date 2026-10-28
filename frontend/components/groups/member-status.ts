import type { MemberStatus } from "@/lib/server/groups";

// One label/badge per roster status, shared by the group progress table and the mentor dashboard.
export const MEMBER_STATUS_BADGE: Record<MemberStatus, { label: string; variant: "default" | "secondary" | "destructive" }> = {
  on_track:      { label: "On track",      variant: "default" },
  needs_support: { label: "Needs support", variant: "secondary" },
  not_engaged:   { label: "Not engaged",   variant: "destructive" },
};
