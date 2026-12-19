import type { ProgressStatus } from "@/lib/server/paths";
import { isOpen } from "@/lib/paths/status";

export interface RevisionSource {
  status: ProgressStatus;
  solved_at: string | null;
  revision_at: string | null;
  reviews?: string[];
  no_revision?: boolean;
}

export type RevisionPhase = "unsolved" | "skipped" | "upcoming" | "due" | "overdue" | "complete";

export interface RevisionStep {
  no: number;
  days: number;
  state: "done" | "next" | "upcoming";
  date: Date;
}

export interface RevisionState {
  phase: RevisionPhase;
  done: number;
  total: number;
  nextDue: Date | null;
  daysUntil: number | null;
  steps: RevisionStep[];
  label: string;
}

const DAY_MS = 86_400_000;

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

export function dayDiff(to: Date, from: Date): number {
  return Math.round((startOfDay(to) - startOfDay(from)) / DAY_MS);
}

function addDays(d: Date, days: number): Date {
  const next = new Date(d);
  next.setDate(next.getDate() + days);
  return next;
}

function relativeDue(daysUntil: number): string {
  if (daysUntil === 0) return "due today";
  return daysUntil < 0 ? `${-daysUntil}d overdue` : `in ${daysUntil}d`;
}

export function revisionState(item: RevisionSource, intervals: number[], now: Date = new Date()): RevisionState {
  const total = intervals.length;
  if (isOpen(item.status) || !item.solved_at) {
    return { phase: "unsolved", done: 0, total, nextDue: null, daysUntil: null, steps: [], label: "—" };
  }

  const reviews = (item.reviews ?? []).map((r) => new Date(r));
  const done = Math.min(reviews.length, total);
  const nextDue = item.no_revision || done >= total || !item.revision_at ? null : new Date(item.revision_at);

  const steps: RevisionStep[] = [];
  let cursor = new Date(item.solved_at);
  intervals.forEach((days, i) => {
    let state: RevisionStep["state"] = "upcoming";
    let date: Date;
    if (i < done) {
      state = "done";
      date = reviews[i];
    } else if (i === done && nextDue) {
      state = "next";
      date = nextDue;
    } else {
      date = addDays(cursor, days);
    }
    steps.push({ no: i + 1, days, state, date });
    cursor = date;
  });

  if (item.no_revision) {
    return { phase: "skipped", done, total, nextDue: null, daysUntil: null, steps, label: "No revision needed" };
  }
  if (done >= total) {
    return { phase: "complete", done, total, nextDue: null, daysUntil: null, steps, label: `${total}/${total} done` };
  }
  if (!nextDue) {
    return { phase: "upcoming", done, total, nextDue: null, daysUntil: null, steps, label: `${done}/${total}` };
  }
  const daysUntil = dayDiff(nextDue, now);
  const phase: RevisionPhase = daysUntil < 0 ? "overdue" : daysUntil === 0 ? "due" : "upcoming";
  return { phase, done, total, nextDue, daysUntil, steps, label: `${done}/${total} · ${relativeDue(daysUntil)}` };
}

export function cumulativeDays(intervals: number[]): number[] {
  let total = 0;
  return intervals.map((d) => (total += d));
}

export function formatRevisionDate(d: Date): string {
  return d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

export function toDateInput(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function fromDateInput(value: string): string {
  return new Date(`${value}T12:00:00`).toISOString();
}
