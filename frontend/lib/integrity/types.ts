export type FlagStatus = "open" | "dismissed" | "confirmed";
export type FlagSource = "practice" | "contest" | "assessment";

export const FLAG_STATUSES: { value: FlagStatus; label: string }[] = [
  { value: "open", label: "Open" },
  { value: "confirmed", label: "Confirmed" },
  { value: "dismissed", label: "Dismissed" },
];

export const FLAG_SOURCE_LABEL: Record<FlagSource, string> = {
  practice: "Practice",
  contest: "Contest",
  assessment: "Assessment",
};

export interface SimilarityFlag {
  id: string;
  status: FlagStatus;
  score: number;
  created_at: string;
  matches: number;
  user_id: string;
  user_name: string;
  source: FlagSource;
  question_title: string;
  context_title: string;
  reviewed_by?: string;
  reviewed_at?: string;
}

export interface SimilarAnswer {
  user_id: string;
  user_name: string;
  language: string;
  code: string;
  score: number;
  submitted_at: string;
}

export interface SimilarityFlagDetail extends SimilarityFlag {
  subject: SimilarAnswer;
  matched: SimilarAnswer[];
}

export function isFlagStatus(v: string | undefined): v is FlagStatus {
  return FLAG_STATUSES.some((s) => s.value === v);
}

export function formatScore(score: number): string {
  return `${Math.round(score * 100)}%`;
}
