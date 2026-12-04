export const EVENT_STATUSES = ["scheduled", "done", "passed", "rejected", "offer"] as const;
export type EventStatus = (typeof EVENT_STATUSES)[number];

export const STATUS_LABEL: Record<EventStatus, string> = {
  scheduled: "Scheduled",
  done: "Done",
  passed: "Passed",
  rejected: "Rejected",
  offer: "Offer",
};

export const STATUS_BADGE: Record<EventStatus, string> = {
  scheduled: "badge-muted",
  done: "badge-success",
  passed: "badge-success",
  rejected: "badge-destructive",
  offer: "badge-success",
};

export const KIND_LABEL: Record<string, string> = {
  interview: "Interview",
  deadline: "Deadline",
  study: "Study",
  other: "Other",
};

export function statusChoices(kind: string | undefined): readonly EventStatus[] {
  if (kind === "interview") return EVENT_STATUSES;
  if (kind === "deadline" || kind === "study") return ["scheduled", "done"];
  return [];
}

export function isEventStatus(value: string | undefined): value is EventStatus {
  return EVENT_STATUSES.some((s) => s === value);
}
