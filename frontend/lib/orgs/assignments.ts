export type AssignmentState = "not_started" | "in_progress" | "completed";

export interface Assignment {
  id: string;
  content_type: "course" | "path";
  content_id: string;
  content_title: string;
  assignee_type: "user" | "group";
  assignee_id: string;
  assignee_name: string;
  due_at: string | null;
  remind_days_before: number;
  assigned_at: string;
  recipients: number;
  completed: number;
  in_progress: number;
  not_started: number;
  overdue: number;
}

export interface AssignmentRecipient {
  user_id: string;
  name: string;
  email: string;
  state: AssignmentState;
  done: number;
  total: number;
  overdue: boolean;
}

export interface AssignmentOption {
  id: string;
  label: string;
}

export interface AssignmentOptions {
  groups: AssignmentOption[];
  members: AssignmentOption[];
  courses: AssignmentOption[];
  paths: AssignmentOption[];
}

/** One open assignment on the learner's own dashboard. */
export interface MyAssignment {
  assignment_id: string;
  content_type: "course" | "path";
  content_id: string;
  title: string;
  slug: string;
  due_at: string | null;
  state: AssignmentState;
  done: number;
  total: number;
  overdue: boolean;
}

export const STATE_LABEL: Record<AssignmentState, string> = {
  not_started: "Not started",
  in_progress: "In progress",
  completed: "Completed",
};

/** "3 Dec 2026", or "No due date". */
export function formatDue(due: string | null): string {
  return due ? new Date(due).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "No due date";
}

/** End of the picked calendar day in the browser's timezone, as an ISO instant; null when empty. */
export function dueFromDateInput(day: string): string | null {
  return day ? new Date(`${day}T23:59:00`).toISOString() : null;
}

/** The yyyy-mm-dd of a stored due instant in the browser's timezone, for a date input. */
export function dateInputFromDue(due: string | null): string {
  if (!due) return "";
  const d = new Date(due);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}
