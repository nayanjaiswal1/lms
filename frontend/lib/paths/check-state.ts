import type { PathItem } from "@/lib/server/paths";
import type { ProgressOp } from "@/lib/paths/progress-ops";
import { revisionState } from "@/lib/paths/revision";

export type CheckState = "todo" | "done" | "due";

export function checkState(item: PathItem, intervals: number[], now: Date | null): CheckState {
  if (item.status === "todo") return "todo";
  if (!now) return item.status === "revisit" ? "due" : "done";
  const { phase } = revisionState(item, intervals, now);
  if (phase === "due" || phase === "overdue") return "due";
  return item.status === "revisit" && phase !== "skipped" && phase !== "complete" ? "due" : "done";
}

export function checkClickOp(state: CheckState, tracked: boolean): ProgressOp {
  if (state === "todo") return { type: "status", status: "done" };
  if (state === "due" && tracked) return { type: "review_add" };
  return { type: "status", status: "todo" };
}
