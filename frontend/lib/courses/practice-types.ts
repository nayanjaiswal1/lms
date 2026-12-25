import type { RunResult, StudentCodingContent } from "@/lib/assessments/types";

export interface PracticeProblem {
  id: string;
  title: string;
  difficulty: string;
  content: StudentCodingContent;
  solved: boolean;
  bookmarked: boolean;
  last_submission: { language: string; code: string } | null;
  success_estimate?: { probability: number; confidence: number; attempts: number };
  hints?: PracticeHints;
  editorial?: PracticeEditorialState;
}

export interface PracticeHints {
  count: number;
  revealed: string[];
  penalty_pct: number;
}

export interface PracticeEditorialState {
  unlocked: boolean;
  attempts_to_go: number;
  solved_without_help: boolean;
}

export type PracticeVerdict = "accepted" | "wrong_answer" | "runtime_error" | "compile_error" | "tle";

export interface PracticeSubmission {
  id: string;
  language: string;
  code: string;
  status: PracticeVerdict;
  tests_passed: number;
  tests_total: number;
  runtime_ms: number;
  created_at: string;
}

export interface PracticeSubmitResult {
  result: RunResult;
  verdict: PracticeVerdict;
  solved: boolean;
  module_completed: boolean;
  points_earned: number;
  standing?: PracticeStanding;
}

export interface PracticeStanding {
  solvers: number;
  runtime_beats_pct?: number;
  memory_beats_pct?: number;
}

export const PRACTICE_VERDICT_LABEL: Record<PracticeVerdict, string> = {
  accepted: "Accepted",
  wrong_answer: "Wrong Answer",
  runtime_error: "Runtime Error",
  compile_error: "Compile Error",
  tle: "Time Limit Exceeded",
};

export const PRACTICE_DIFFICULTY: Record<string, { label: string; className: string }> = {
  beginner: { label: "Easy", className: "text-success" },
  intermediate: { label: "Medium", className: "text-warning" },
  advanced: { label: "Hard", className: "text-destructive" },
  expert: { label: "Expert", className: "text-expert" },
};

export const PRACTICE_LANGUAGE_LABEL: Record<string, string> = {
  python: "Python",
  javascript: "JavaScript",
  typescript: "TypeScript",
  go: "Go",
  java: "Java",
  cpp: "C++",
  c: "C",
  rust: "Rust",
};
