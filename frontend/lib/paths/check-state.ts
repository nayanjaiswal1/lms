import type { PathItem } from "@/lib/server/paths";
import type { ProgressOp } from "@/lib/paths/progress-ops";
import { revisionState } from "@/lib/paths/revision";

/** What a problem's checkbox shows: unsolved, solved, or solved with a revision waiting. */
export type CheckState = "todo" | "done" | "due";

/** `due` once the next revision's day has come (or the problem was marked to revisit) and a revision can still be logged. */
export function checkState(item: PathItem, intervals: number[], now: Date | null): CheckState {
  if (item.status === "todo") return "todo";
  if (!now) return item.status === "revisit" ? "due" : "done";
  const { phase } = revisionState(item, intervals, now);
  if (phase === "due" || phase === "overdue") return "due";
  return item.status === "revisit" && phase !== "skipped" && phase !== "complete" ? "due" : "done";
}

/**
 * What a click on the checkbox does: solve, un-solve (history is kept), or — when a revision is due — log it as
 * done today, so the checkbox goes back to solved without opening the revision panel. Progress kept in the
 * browser has no revisions, so it only toggles.
 */
export function checkClickOp(state: CheckState, tracked: boolean): ProgressOp {
  if (state === "todo") return { type: "status", status: "done" };
  if (state === "due" && tracked) return { type: "review_add" };
  return { type: "status", status: "todo" };
}
