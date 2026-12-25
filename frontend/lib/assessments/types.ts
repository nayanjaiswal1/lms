import type { AwardResult } from "@/lib/server/rewards";

export interface ProctoringConfig {
  require_fullscreen: boolean;
  fullscreen_exit_action: "pause" | "continue" | "auto_submit";
  block_copy_paste: boolean;
  block_right_click: boolean;
  block_devtools: boolean;
  max_tab_switches: number;
  max_focus_loss: number;
  auto_submit_on_violation: boolean;
  heartbeat_seconds: number;
  require_camera: boolean;
  allow_secondary_camera: boolean;
}

export interface Assessment {
  id: string;
  title: string;
  slug: string;
  description: string | null;
  type: "mcq" | "coding" | "mixed";
  status: "draft" | "published" | "scheduled" | "active" | "completed" | "archived";
  mock_mode: boolean;
  parent_type: string;
  parent_id: string | null;
  duration_minutes: number;
  pass_percentage: number;
  max_attempts: number;
  total_points: number;
  shuffle_questions: boolean;
  shuffle_options: boolean;
  allow_backtrack: boolean;
  show_results: boolean;
  starts_at: string | null;
  ends_at: string | null;
  proctoring: ProctoringConfig;
  question_count: number;
  short_code?: string | null;
  created_at: string;
  course_id: string | null;
  course_title: string | null;
}

export interface AssignedAssessment extends Assessment {
  attempts_used: number;
  best_percentage: number | null;
  best_passed: boolean | null;
  active_attempt_id: string | null;
  evaluating_attempt_id: string | null;
}

export type ResultSourceType = "course" | "group" | "direct";

export interface AssessmentResult {
  assessment_id: string;
  title: string;
  pass_percentage: number;
  attempt_count: number;
  best_percentage: number;
  passed: boolean;
  last_at: string;
  attempts: { id: string; percentage: number; passed: boolean }[];
  source: {
    type: ResultSourceType;
    id: string | null;
    title: string | null;
    slug: string | null;
    path: { name: string; slug: string } | null;
  };
}

export interface Question {
  id: string;
  type: "mcq" | "coding" | "subjective" | "fill_blank" | "code_order";
  title: string;
  difficulty: string;
  default_points: number;
  tags: string[];
  status: string;
  current_version: number;
  category_id: string | null;
  content?: unknown;
}

export interface Category {
  id: string;
  org_id: string;
  parent_id: string | null;
  name: string;
  slug: string;
}

export interface QuestionUsage {
  question_id: string;
  assessment_id: string;
  assessment_title: string;
  course_id: string | null;
  course_title: string | null;
}

interface StudentMCQContent {
  prompt: string;
  multiple: boolean;
  options: { id: string; text: string }[];
}

export interface StudentCodingContent {
  prompt: string;
  languages: string[];
  starter_code: Record<string, string>;
  time_limit_ms: number;
  memory_limit_kb: number;
  sample_cases: { stdin: string; expected: string }[];
  hidden_count: number;
}

interface StudentSubjectiveContent {
  prompt: string;
}

interface CaseResult {
  case_id: string;
  passed: boolean;
  hidden: boolean;
  weight: number;
  stdout?: string;
  stderr?: string;
  status: "accepted" | "wrong_answer" | "runtime_error" | "compile_error" | "tle";
  runtime_ms: number;
}

export interface RunResult {
  status: "passed" | "failed" | "error";
  compile_output?: string;
  tests_total: number;
  tests_passed: number;
  runtime_ms: number;
  memory_kb: number;
  cases: CaseResult[];
}

interface StudentMCQQuestion {
  assessment_question_id: string;
  question_id: string;
  type: "mcq";
  title: string;
  difficulty: string;
  position: number;
  points: number;
  content: StudentMCQContent;
}

interface StudentCodingQuestion {
  assessment_question_id: string;
  question_id: string;
  type: "coding";
  title: string;
  difficulty: string;
  position: number;
  points: number;
  content: StudentCodingContent;
}

interface StudentSubjectiveQuestion {
  assessment_question_id: string;
  question_id: string;
  type: "subjective";
  title: string;
  difficulty: string;
  position: number;
  points: number;
  content: StudentSubjectiveContent;
}

interface StudentFillBlankQuestion {
  assessment_question_id: string;
  question_id: string;
  type: "fill_blank";
  title: string;
  difficulty: string;
  position: number;
  points: number;
  content: { prompt: string; blank_count: number };
}

interface StudentCodeOrderQuestion {
  assessment_question_id: string;
  question_id: string;
  type: "code_order";
  title: string;
  difficulty: string;
  position: number;
  points: number;
  content: { prompt: string; language: string; blocks: { id: string; text: string }[] };
}

export type StudentQuestion =
  | StudentMCQQuestion
  | StudentCodingQuestion
  | StudentSubjectiveQuestion
  | StudentFillBlankQuestion
  | StudentCodeOrderQuestion;

export function isMCQQuestion(q: StudentQuestion): q is StudentMCQQuestion {
  return q.type === "mcq";
}

export function isCodingQuestion(q: StudentQuestion): q is StudentCodingQuestion {
  return q.type === "coding";
}

export function isSubjectiveQuestion(q: StudentQuestion): q is StudentSubjectiveQuestion {
  return q.type === "subjective";
}

export const QUESTION_TYPE_LABELS: Record<StudentQuestion["type"], string> = {
  mcq: "MCQ",
  coding: "Coding",
  subjective: "Subjective",
  fill_blank: "Fill in the blank",
  code_order: "Code ordering",
};

export interface QuestionSection {
  type: StudentQuestion["type"];
  label: string;
  startIndex: number;
  count: number;
  answeredCount: number;
}

export interface Attempt {
  id: string;
  assessment_id: string;
  user_id: string;
  org_id: string;
  status: "created" | "in_progress" | "submitted" | "evaluating" | "evaluated" | "eval_failed" | "expired";
  attempt_number: number;
  started_at: string | null;
  submitted_at: string | null;
  expires_at: string | null;
  duration_seconds: number;
  score: number | null;
  max_score: number | null;
  percentage: number | null;
  passed: boolean | null;
  auto_submitted: boolean;
  reward_result?: AwardResult;
}

export interface AttemptMeta {
  title: string;
  duration_minutes: number;
  allow_backtrack: boolean;
  mock_mode: boolean;
  total_points: number;
  pass_percentage: number;
}

export interface SavedAnswer {
  assessment_question_id: string;
  answer: unknown;
  transcript: string | null;
  marked: boolean;
}

export interface AttemptPayload {
  attempt: Attempt;
  questions: StudentQuestion[];
  answers: SavedAnswer[];
  resumed: boolean;
  proctoring: ProctoringConfig;
  meta: AttemptMeta;
  session_token: string;
}

export const SESSION_SUPERSEDED_MESSAGE =
  "Your session moved to another device or tab. This window is no longer active.";

export interface EvaluationRow {
  id: string;
  question_id: string | null;
  scope: "question" | "overall";
  score_technical_accuracy: number | null;
  score_completeness: number | null;
  score_communication: number | null;
  score_clarity: number | null;
  score_structure: number | null;
  score_confidence: number | null;
  score_seniority_alignment: number | null;
  composite_score: number | null;
  readiness_score: number | null;
  strengths: string[];
  weaknesses: string[];
  missing_concepts: string[];
  incorrect_concepts: string[];
  improvements: string[];
  better_answer: string | null;
  reference_comparison: string | null;
  review_required: boolean;
  ai_model: string | null;
  created_at: string;
}

export interface FullEvaluation {
  status: string;
  overall: EvaluationRow | null;
  per_question: EvaluationRow[];
}

export interface SkillTrend {
  skill: string;
  latest_score: number;
  avg_score: number;
  attempt_count: number;
  is_weak: boolean;
  is_strong: boolean;
  last_attempt_at: string;
}

export interface StudentProgress {
  total_evaluated: number;
  latest_readiness_score: number | null;
  avg_readiness_score: number;
  skill_trends: SkillTrend[];
}

export interface ReviewQueueItem {
  attempt_id: string;
  user_id: string;
  user_name: string;
  assessment_id: string;
  assessment_title: string;
  composite_score: number | null;
  injection_score: number;
  created_at: string;
}

export interface ReviewItem {
  question_id: string;
  title: string;
  type: Question["type"];
  position: number;
  max_points: number;
  points_awarded: number;
  is_correct: boolean | null;
  answer: unknown;
  correct_answer?: { selected?: string[]; blanks?: string[]; order?: string[] };
  explanation?: string;
  coding_result?: { status: string; tests_passed: number; tests_total: number };
  options?: { id: string; text: string }[];
  prompt?: string;
}

export interface AssessmentAnalytics {
  assessment_id: string;
  total_attempts: number;
  evaluated: number;
  avg_percentage: number;
  pass_rate: number;
  avg_duration_sec: number;
  high_score: number;
  low_score: number;
  score_buckets: Record<string, number>;
  question_stats: {
    question_id: string;
    title: string;
    type: string;
    answered: number;
    correct_rate: number;
    avg_points: number;
  }[];
  flagged_attempts: number;
}

export interface AttemptRow {
  id: string;
  user_id: string;
  user_name: string;
  user_email: string;
  status: string;
  attempt_number: number;
  percentage: number | null;
  passed: boolean | null;
  duration_sec: number;
  flags: number;
}

interface GradingQueueItem {
  attempt_id: string;
  assessment_id: string;
  assessment_title: string;
  user_id: string | null;
  user_name: string | null;
  status: string;
  submitted_at: string | null;
  ungraded_answers: number;
}

export interface GradingQueue {
  total: number;
  limit: number;
  items: GradingQueueItem[];
}
