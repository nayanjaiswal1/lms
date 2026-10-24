import type { ProgressStatus } from "@/lib/server/sheets";

/** The fields of a sheet item that describe its revision progress. */
export interface RevisionSource {
  status: ProgressStatus;
  solved_at: string | null;
  revision_at: string | null;
  /** Date of each revision done, oldest first. */
  reviews?: string[];
  /** Marked "no revision needed". */
  no_revision?: boolean;
}

export type RevisionPhase = "unsolved" | "skipped" | "upcoming" | "due" | "overdue" | "complete";

export interface RevisionStep {
  /** 1-based revision number. */
  no: number;
  /** Days this step waits after the previous milestone. */
  days: number;
  state: "done" | "next" | "upcoming";
  /** When it was done (done), is due (next) or is projected to be due (upcoming). */
  date: Date;
}

export interface RevisionState {
  phase: RevisionPhase;
  done: number;
  total: number;
  nextDue: Date | null;
  /** Calendar days until the next revision; negative when overdue. */
  daysUntil: number | null;
  steps: RevisionStep[];
  /** Short text for a table cell or chip, e.g. `1/4 · in 3d`. */
  label: string;
}

const DAY_MS = 86_400_000;

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

/** Whole calendar days from `from` to `to` (local time). */
export function dayDiff(to: Date, from: Date): number {
  return Math.round((startOfDay(to) - startOfDay(from)) / DAY_MS);
}

function addDays(d: Date, days: number): Date {
  const next = new Date(d);
  next.setDate(next.getDate() + days);
  return next;
}

/** `due today`, `2d overdue` or `in 3d` for a number of calendar days until a revision. */
export function relativeDue(daysUntil: number): string {
  if (daysUntil === 0) return "due today";
  return daysUntil < 0 ? `${-daysUntil}d overdue` : `in ${daysUntil}d`;
}

/**
 * Where an item stands in the sheet's revision schedule. The server owns the
 * next due date (`revision_at`); the steps after it are projected from it.
 */
export function revisionState(item: RevisionSource, intervals: number[], now: Date = new Date()): RevisionState {
  const total = intervals.length;
  if (item.status === "todo" || !item.solved_at) {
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

/** The cumulative day each step lands on if every revision is done on time, for previewing a schedule. */
export function cumulativeDays(intervals: number[]): number[] {
  let total = 0;
  return intervals.map((d) => (total += d));
}

/** `Mar 3`: how a revision date is shown everywhere. */
export function formatRevisionDate(d: Date): string {
  return d.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

/** The `YYYY-MM-DD` value of an `<input type="date">` for a local date. */
export function toDateInput(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** A picked `YYYY-MM-DD` as the ISO timestamp sent to the API (local noon, so the calendar day survives UTC). */
export function fromDateInput(value: string): string {
  return new Date(`${value}T12:00:00`).toISOString();
}
