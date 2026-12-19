import type { PathItem } from "@/lib/server/paths";
import type { ProgressOp } from "@/lib/paths/progress-ops";
import { revisionState } from "@/lib/paths/revision";
import { isOpen } from "@/lib/paths/status";

export type CheckState = "todo" | "done" | "due";

export function checkState(item: PathItem, intervals: number[], now: Date | null): CheckState {
  if (isOpen(item.status)) return "todo";
  if (!now) return item.status === "gap" ? "due" : "done";
  const { phase } = revisionState(item, intervals, now);
  if (phase === "due" || phase === "overdue") return "due";
  return item.status === "gap" && phase !== "skipped" && phase !== "complete" ? "due" : "done";
}

export function checkClickOp(state: CheckState, tracked: boolean): ProgressOp {
  if (state === "todo") return { type: "status", status: "known" };
  if (state === "due" && tracked) return { type: "review_add" };
  return { type: "status", status: "new" };
}
