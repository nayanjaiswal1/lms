export const STATUSES = ["not_attempted", "in_progress", "needs_revision", "mastered"] as const;
export const IMPORTANCES = ["critical", "high", "medium", "low"] as const;

export type Status = (typeof STATUSES)[number];
export type Importance = (typeof IMPORTANCES)[number];

export const STATUS_LABEL: Record<Status, string> = {
  not_attempted: "Not attempted",
  in_progress: "In progress",
  needs_revision: "Needs revision",
  mastered: "Mastered",
};

export interface Question {
  id: string;
  topic: string;
  title: string;
  answer: string;
  takeaways: string[];
  importance: Importance;
  status: Status;
  mastery: number;
  attempt_count: number;
  last_attempt_at: string | null;
  starred: boolean;
  notes: string;
  created_at: string;
  updated_at: string;
}

export interface Attempt {
  id: string;
  answer: string;
  code: string | null;
  score: number;
  feedback: string;
  gaps: string[];
  source: "app" | "claude" | "claude_code";
  created_at: string;
}

export interface QuestionDetail extends Question {
  attempts: Attempt[];
  related: Question[];
}

export interface TopicStat {
  topic: string;
  total: number;
  attempted: number;
  needs_revision: number;
  mastery: number;
}

export interface Overview {
  total: number;
  added_this_week: number;
  attempted: number;
  needs_revision: number;
  mastered_topics: number;
  readiness: number;
  topics: TopicStat[];
  priority: Question[];
}

export interface QuestionFilter {
  q?: string;
  topic?: string;
  status?: string;
  importance?: string;
  starred?: string;
  offset?: number;
  limit?: number;
}

export interface Analysis {
  id: string;
  title: string;
  company: string;
  jd_text?: string;
  created_at: string;
}

export interface AnalysisDetail extends Analysis {
  readiness: number;
  matched: number;
  created: number;
  topics: TopicStat[];
  gaps: { topic: string; coverage: number; missing: number; importance: Importance }[];
  questions: (Question & { kind: "matched" | "created" })[];
}

export function formText(fd: FormData, key: string): string {
  const v = fd.get(key);
  return typeof v === "string" ? v.trim() : "";
}
