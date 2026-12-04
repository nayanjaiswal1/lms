import type { HighlightKind } from "@/lib/server/entries";

export const HIGHLIGHT_KIND_LABEL: Record<HighlightKind, string> = {
  habit: "Goal",
  task_done: "Task done",
  task_new: "New task",
  buy_new: "Buy list",
  goal: "🎯 New goal",
  learned: "📘 Learned",
};
