export const PROGRESS_STATUSES = ["new", "learning", "gap", "stuck", "taught", "fixed", "known", "mastered", "suppressed"] as const;
export type ProgressStatus = (typeof PROGRESS_STATUSES)[number];

export const PROGRESS_STATUS_LABEL: Record<ProgressStatus, string> = {
  new: "New",
  learning: "Learning",
  gap: "Revisit",
  stuck: "Stuck",
  taught: "Taught",
  fixed: "Fixed",
  known: "Known",
  mastered: "Mastered",
  suppressed: "Hidden",
};

const DONE = new Set<ProgressStatus>(["taught", "fixed", "known", "mastered"]);

export const isDone = (status: ProgressStatus) => DONE.has(status);
export const isOpen = (status: ProgressStatus) => !DONE.has(status) && status !== "gap";
