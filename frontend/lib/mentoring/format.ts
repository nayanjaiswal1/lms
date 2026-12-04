import type { MentorChangeRequestStatus, MentorReportStatus } from "@/lib/constants";

type BadgeVariant = "default" | "secondary" | "outline" | "destructive";

export const CHANGE_REQUEST_STATUS_VARIANT: Record<MentorChangeRequestStatus, BadgeVariant> = {
  pending: "outline",
  approved: "default",
  denied: "destructive",
};

export const REPORT_STATUS_VARIANT: Record<MentorReportStatus, BadgeVariant> = {
  open: "outline",
  reviewing: "default",
  resolved: "secondary",
  dismissed: "destructive",
};

export function formatResponseTime(minutes: number | null): string | null {
  if (minutes === null) return null;
  if (minutes < 60) return `${Math.round(minutes)}m`;
  return `${(minutes / 60).toFixed(1)}h`;
}

export function formatMentorHeadline(role: string | null, years: number | null): string | null {
  const yearsLabel = years !== null ? `${years} yr${years === 1 ? "" : "s"} experience` : null;
  return [role, yearsLabel].filter(Boolean).join(" · ") || null;
}

export function formatDuration(hours: number | null): string | null {
  if (hours === null) return null;
  return `${hours.toFixed(hours < 10 ? 1 : 0)}h`;
}

const RELATIVE_TIME = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" });
const RELATIVE_UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 60 * 60 * 24 * 365],
  ["month", 60 * 60 * 24 * 30],
  ["week", 60 * 60 * 24 * 7],
  ["day", 60 * 60 * 24],
  ["hour", 60 * 60],
  ["minute", 60],
];

export function formatLastActive(iso: string | null): string | null {
  if (iso === null) return null;
  const seconds = (new Date(iso).getTime() - Date.now()) / 1000;
  for (const [unit, secondsInUnit] of RELATIVE_UNITS) {
    if (Math.abs(seconds) >= secondsInUnit) {
      return RELATIVE_TIME.format(Math.round(seconds / secondsInUnit), unit);
    }
  }
  return RELATIVE_TIME.format(0, "minute");
}
