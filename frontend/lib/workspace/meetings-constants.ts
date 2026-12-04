import type { MeetingKind } from "@/lib/workspace/types";

export const MEETING_KIND_LABEL: Record<MeetingKind, string> = {
  kickoff: "Kickoff",
  sprint_planning: "Sprint planning",
  standup: "Standup",
  design_review: "Design review",
  retro: "Retro",
  demo: "Demo",
};
