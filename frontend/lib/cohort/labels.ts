import type { ApplicationStatus, AttendanceStatus } from "./types";

export const APPLICATION_LABELS: Record<ApplicationStatus, string> = {
  pending: "Waiting for a decision",
  accepted: "Accepted",
  waitlisted: "On the waiting list",
  rejected: "Not accepted",
  withdrawn: "Withdrawn",
};

export const ATTENDANCE_LABELS: Record<AttendanceStatus, string> = {
  present: "Present",
  late: "Late",
  partial: "Partly there",
  absent: "Absent",
  excused: "Excused",
};
