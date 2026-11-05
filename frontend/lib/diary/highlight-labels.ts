import type { HighlightKind } from "@/lib/server/entries";

// Single source of truth for how each AI-detected highlight kind is labeled
// in the UI (editor <mark> tooltip and the analyze review panel). A "goal"
// span creates a new habit; a "habit" span completes an
// existing one — both surface as "Goal" here, matching the diary page's
// Goals strip (see GoalStatus in internal/diary/models.go). A "learned" span
// is filed as a learning journal entry.
export const HIGHLIGHT_KIND_LABEL: Record<HighlightKind, string> = {
  habit: "Goal",
  task_done: "Task done",
  task_new: "New task",
  buy_new: "Buy list",
  goal: "🎯 New goal",
  learned: "📘 Learned",
};
