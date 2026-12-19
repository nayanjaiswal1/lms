import type { ProgressStatus, PathItem } from "@/lib/server/paths";
import { isDone, isOpen } from "@/lib/paths/status";

export type ProgressOp =
  | { type: "status"; status: ProgressStatus }
  | { type: "starred"; starred: boolean }
  | { type: "no_revision"; no_revision: boolean }
  | { type: "revision_at"; revision_at: string }
  | { type: "solved_at"; solved_at: string }
  | { type: "review_add"; reviewed_at?: string }
  | { type: "review_date"; review_no: number; reviewed_at: string }
  | { type: "review_undo" }
  | { type: "review_reset" };

export interface ProgressUpdate {
  topic_tag: string;
  ops: ProgressOp[];
}

const LAST_WINS: ReadonlySet<ProgressOp["type"]> = new Set(["starred", "no_revision", "revision_at"]);

export function appendOp(ops: readonly ProgressOp[], op: ProgressOp): ProgressOp[] {
  const last = ops.at(-1);
  if (last && last.type === op.type && LAST_WINS.has(op.type)) return [...ops.slice(0, -1), op];
  return [...ops, op];
}

function addDays(anchor: string, days: number): string {
  const d = new Date(anchor);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString();
}

function nextDue(item: PathItem, intervals: number[]): string | null {
  const anchor = item.reviews.at(-1) ?? item.solved_at;
  if (!anchor || item.review_count >= intervals.length) return null;
  return addDays(anchor, intervals[item.review_count]);
}

function recomputeDue(item: PathItem, intervals: number[]): PathItem {
  if (!isDone(item.status)) return item;
  return { ...item, revision_at: item.no_revision ? null : nextDue(item, intervals) };
}

function applyOp(item: PathItem, op: ProgressOp, intervals: number[], now: string): PathItem {
  switch (op.type) {
    case "status": {
      if (op.status === "gap") return { ...item, status: "gap", revision_at: now };
      if (!isDone(op.status)) return { ...item, status: op.status, revision_at: null };
      if (isDone(item.status)) return { ...item, status: op.status };
      const fresh = !item.solved_at;
      const next: PathItem = fresh
        ? { ...item, status: op.status, solved_at: now, reviews: [], review_count: 0, no_revision: false }
        : { ...item, status: op.status, solved_at: item.solved_at ?? now };
      return recomputeDue(next, intervals);
    }
    case "starred":
      return { ...item, is_starred: op.starred };
    case "no_revision": {
      if (isOpen(item.status)) return item;
      const next = { ...item, no_revision: op.no_revision };
      if (op.no_revision) return { ...next, revision_at: null };
      return next.status === "gap" ? { ...next, revision_at: now } : recomputeDue(next, intervals);
    }
    case "revision_at":
      return isOpen(item.status) ? item : { ...item, revision_at: op.revision_at };
    case "review_add": {
      if (isOpen(item.status) || item.no_revision || item.reviews.length >= intervals.length) return item;
      const at = op.reviewed_at ?? now;
      const count = item.reviews.length + 1;
      return { ...item, status: isDone(item.status) ? item.status : "known", reviews: [...item.reviews, at], review_count: count, revision_at: nextDueAfter(at, intervals, count) };
    }
    case "solved_at":
      return isOpen(item.status) || !item.solved_at ? item : recomputeDue({ ...item, solved_at: op.solved_at }, intervals);
    case "review_date": {
      if (op.review_no < 1 || op.review_no > item.reviews.length) return item;
      const reviews = item.reviews.map((r, i) => (i === op.review_no - 1 ? op.reviewed_at : r));
      const next = { ...item, reviews };
      return op.review_no === reviews.length ? recomputeDue(next, intervals) : next;
    }
    case "review_undo": {
      if (item.reviews.length === 0) return item;
      const reviews = item.reviews.slice(0, -1);
      return recomputeDue({ ...item, reviews, review_count: reviews.length }, intervals);
    }
    case "review_reset":
      return recomputeDue({ ...item, reviews: [], review_count: 0 }, intervals);
  }
}

function nextDueAfter(at: string, intervals: number[], done: number): string | null {
  return done >= intervals.length ? null : addDays(at, intervals[done]);
}

export function applyOps(item: PathItem, ops: readonly ProgressOp[], intervals: number[], now: Date = new Date()): PathItem {
  const stamp = now.toISOString();
  return ops.reduce((current, op) => applyOp(current, op, intervals, stamp), { ...item, reviews: item.reviews ?? [] });
}
