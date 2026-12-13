export const IMPORTANCES = ["critical", "high", "medium", "low"] as const;
export const STATES = ["new", "learning", "weak", "due", "mastered", "hidden"] as const;

export type Importance = (typeof IMPORTANCES)[number];
export type State = (typeof STATES)[number];
export type PointStatus = "new" | "learning" | "gap" | "stuck" | "taught" | "fixed" | "mastered" | "known" | "suppressed";

export const STATE_LABEL: Record<State, string> = {
  new: "Not attempted",
  learning: "Learning",
  weak: "Weak",
  due: "Due",
  mastered: "Mastered",
  hidden: "Hidden",
};

export const HIT_SCORE = 70;

export const STATUS_LABEL: Record<PointStatus, string> = {
  new: "Not attempted",
  learning: "Learning",
  taught: "Learning",
  fixed: "Improving",
  gap: "Weak",
  stuck: "Stuck",
  mastered: "Mastered",
  known: "Mastered",
  suppressed: "Hidden",
};

export interface Question {
  id: string;
  concept: string;
  subject: string;
  point_key: string;
  title: string;
  answer: string;
  takeaways: string[];
  importance: Importance;
  status: PointStatus;
  level: number;
  mastery: number;
  attempt_count: number;
  last_seen_at: string | null;
  due_at: string | null;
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
  source: "app" | "self" | "claude" | "claude_code";
  created_at: string;
}

export interface QuestionDetail extends Question {
  attempts: Attempt[];
  related: Question[];
}

interface TopicStat {
  concept: string;
  subject: string;
  total: number;
  attempted: number;
  weak: number;
  due: number;
  mastery: number;
}

export interface Analysis {
  id: string;
  title: string;
  company: string;
  jd_text?: string;
  created_at: string;
}

export interface Overview {
  total: number;
  added_this_week: number;
  attempted: number;
  weak: number;
  due: number;
  mastered: number;
  readiness: number;
  topics: TopicStat[];
  priority: Question[];
  latest_jd: Analysis | null;
}

export interface QuestionFilter {
  q?: string;
  topic?: string;
  subject?: string;
  state?: string;
  importance?: string;
  starred?: string;
  offset?: number;
  limit?: number;
}

export interface AnalysisDetail extends Analysis {
  readiness: number;
  matched: number;
  created: number;
  topics: TopicStat[];
  gaps: { concept: string; coverage: number; missing: number; importance: Importance }[];
  questions: (Question & { kind: "matched" | "created" })[];
}

export const isDue = (q: Pick<Question, "due_at" | "status">) =>
  q.status !== "suppressed" && q.due_at !== null && new Date(q.due_at).getTime() <= Date.now();

export function formText(fd: FormData, key: string): string {
  const v = fd.get(key);
  return typeof v === "string" ? v.trim() : "";
}
