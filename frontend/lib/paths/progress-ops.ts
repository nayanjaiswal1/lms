import type { ProgressStatus, PathItem } from "@/lib/server/paths";

/**
 * One change to a problem's progress, as sent to `POST /api/progress/bulk`. Mirrors
 * backend/internal/paths (ProgressOp): keep both in sync.
 */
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

/** The ordered changes queued for one problem. */
export interface ProgressUpdate {
  topic_tag: string;
  ops: ProgressOp[];
}

// Setting a value twice in a row is the same as setting it once, so the earlier of two adjacent ones is dropped.
// Everything else is kept exactly as clicked: status and revision changes depend on the state before them (a
// done -> revisit pair is not the same as revisit alone), so the server replays them in order.
const LAST_WINS: ReadonlySet<ProgressOp["type"]> = new Set(["starred", "no_revision", "revision_at"]);

/** `ops` with `op` appended, replacing the previous op instead when both set the same value. */
export function appendOp(ops: readonly ProgressOp[], op: ProgressOp): ProgressOp[] {
  const last = ops.at(-1);
  if (last && last.type === op.type && LAST_WINS.has(op.type)) return [...ops.slice(0, -1), op];
  return [...ops, op];
}

/** `anchor` plus `days` calendar days (UTC, like the backend). */
function addDays(anchor: string, days: number): string {
  const d = new Date(anchor);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString();
}

/** When the next revision is due: the latest milestone plus the step after the revisions done; null once all are done. */
function nextDue(item: PathItem, intervals: number[]): string | null {
  const anchor = item.reviews.at(-1) ?? item.solved_at;
  if (!anchor || item.review_count >= intervals.length) return null;
  return addDays(anchor, intervals[item.review_count]);
}

/** Re-dates the next revision of a solved problem; a no-op for any other (the backend's recomputeDue). */
function recomputeDue(item: PathItem, intervals: number[]): PathItem {
  if (item.status !== "done") return item;
  return { ...item, revision_at: item.no_revision ? null : nextDue(item, intervals) };
}

/** One op applied the way the backend will apply it; ops the backend would reject leave the item unchanged. */
function applyOp(item: PathItem, op: ProgressOp, intervals: number[], now: string): PathItem {
  switch (op.type) {
    case "status": {
      // an un-check keeps the solve date, the revisions and "no revision needed"; only the next due date goes
      if (op.status === "todo") return { ...item, status: "todo", revision_at: null };
      // ticking on this sheet confirms it here, whether or not it was solved elsewhere first
      if (op.status === "revisit") return { ...item, status: "revisit", revision_at: now, solved_elsewhere: false };
      // a problem never solved starts a fresh schedule; one solved before resumes it
      const fresh = !item.solved_at;
      const next: PathItem = fresh
        ? { ...item, status: "done", solved_at: now, reviews: [], review_count: 0, no_revision: false, solved_elsewhere: false }
        : { ...item, status: "done", solved_at: item.solved_at ?? now, solved_elsewhere: false };
      return recomputeDue(next, intervals);
    }
    case "starred":
      return { ...item, is_starred: op.starred };
    case "no_revision": {
      if (item.status === "todo") return item;
      const next = { ...item, no_revision: op.no_revision };
      if (op.no_revision) return { ...next, revision_at: null };
      return next.status === "revisit" ? { ...next, revision_at: now } : recomputeDue(next, intervals);
    }
    case "revision_at":
      return item.status === "todo" ? item : { ...item, revision_at: op.revision_at };
    case "review_add": {
      if (item.status === "todo" || item.no_revision || item.reviews.length >= intervals.length) return item;
      const at = op.reviewed_at ?? now;
      const count = item.reviews.length + 1;
      return { ...item, status: "done", reviews: [...item.reviews, at], review_count: count, revision_at: nextDueAfter(at, intervals, count) };
    }
    case "solved_at":
      return item.status === "todo" || !item.solved_at ? item : recomputeDue({ ...item, solved_at: op.solved_at }, intervals);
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

/**
 * The problem as it will look once the queued `ops` are saved: what the page shows while the (debounced) save is
 * still on its way. The server's answer replaces it.
 */
export function applyOps(item: PathItem, ops: readonly ProgressOp[], intervals: number[], now: Date = new Date()): PathItem {
  const stamp = now.toISOString();
  return ops.reduce((current, op) => applyOp(current, op, intervals, stamp), { ...item, reviews: item.reviews ?? [] });
}
