export type {
  Attendee,
  AttendeeRole,
  CalendarEvent,
  CalendarEventDetail,
  CalendarEventPriority,
  CalendarEventScope,
  EventInvite,
  RsvpStatus,
} from "@/lib/server/calendar";

import type { AttendeeRole, CalendarEventPriority } from "@/lib/server/calendar";

export const CALENDAR_PRIORITY_OPTIONS: {
  label: string;
  value: CalendarEventPriority;
  badgeClassName: string;
  swatchClassName: string;
}[] = [
  { label: "Low",    value: "low",    badgeClassName: "badge-muted",       swatchClassName: "bg-muted-foreground" },
  { label: "Medium", value: "medium", badgeClassName: "badge-info",        swatchClassName: "bg-primary" },
  { label: "High",   value: "high",   badgeClassName: "badge-warning",     swatchClassName: "bg-warning" },
  { label: "Urgent", value: "urgent", badgeClassName: "badge-destructive", swatchClassName: "bg-destructive" },
];

export const CALENDAR_PRIORITY_RANK: Record<CalendarEventPriority, number> = Object.fromEntries(
  [...CALENDAR_PRIORITY_OPTIONS].reverse().map((opt, i) => [opt.value, i]),
) as Record<CalendarEventPriority, number>;
export const CALENDAR_PRIORITY_UNSET_RANK = CALENDAR_PRIORITY_OPTIONS.length;

export const ATTENDEE_ROLE_OPTIONS: { label: string; value: AttendeeRole }[] = [
  { label: "Owner",  value: "owner" },
  { label: "Editor", value: "editor" },
  { label: "Viewer", value: "viewer" },
];

export const CALENDAR_VIEW = {
  DAY:    "day",
  WEEK:   "week",
  MONTH:  "month",
  AGENDA: "agenda",
} as const;
export type CalendarView = (typeof CALENDAR_VIEW)[keyof typeof CALENDAR_VIEW];

export const CALENDAR_VIEW_OPTIONS = [
  { label: "Day",    value: CALENDAR_VIEW.DAY },
  { label: "Week",   value: CALENDAR_VIEW.WEEK },
  { label: "Month",  value: CALENDAR_VIEW.MONTH },
  { label: "Agenda", value: CALENDAR_VIEW.AGENDA },
] as const;

export const CALENDAR_LAYER = {
  MINE:       "mine",
  GROUP:      "group",
  COURSE:     "course",
  MENTOR:     "mentor",
  ASSESSMENT: "assessment",
} as const;
export type CalendarLayer = (typeof CALENDAR_LAYER)[keyof typeof CALENDAR_LAYER];

export const CALENDAR_LAYER_OPTIONS: {
  label: string;
  value: CalendarLayer;
  swatchClassName: string;
  badgeClassName: string;
}[] = [
  { label: "My events",       value: CALENDAR_LAYER.MINE,       swatchClassName: "bg-primary",          badgeClassName: "badge-info" },
  { label: "Group",           value: CALENDAR_LAYER.GROUP,       swatchClassName: "bg-success",         badgeClassName: "badge-success" },
  { label: "Course",          value: CALENDAR_LAYER.COURSE,      swatchClassName: "bg-muted-foreground", badgeClassName: "badge-muted" },
  { label: "Mentor sessions", value: CALENDAR_LAYER.MENTOR,      swatchClassName: "bg-destructive",     badgeClassName: "badge-destructive" },
  { label: "Assessments",     value: CALENDAR_LAYER.ASSESSMENT,  swatchClassName: "bg-warning",         badgeClassName: "badge-warning" },
];
