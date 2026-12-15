export type ContestPhase = "draft" | "upcoming" | "running" | "ended";
export type ContestScoring = "icpc" | "points";

export interface ContestProblem {
  id: string;
  title?: string;
  difficulty?: string;
  points: number;
  position: number;
}

export interface Contest {
  id: string;
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
  scoring: ContestScoring;
  freeze_minutes: number;
  late_join: boolean;
  phase: ContestPhase;
  participants: number;
  registered: boolean;
  organiser: boolean;
  problems: ContestProblem[];
}

export interface ContestInput {
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
  scoring: ContestScoring;
  freeze_minutes: number;
  late_join: boolean;
  problems: { problem_id: string; points: number }[];
}

export interface BoardCell {
  problem_id: string;
  solved: boolean;
  attempts: number;
  minute?: number;
}

export interface BoardRow {
  rank: number;
  user_id: string;
  name: string;
  solved: number;
  score: number;
  penalty_minutes: number;
  cells: BoardCell[];
}

export interface ContestBoard {
  frozen: boolean;
  problems: ContestProblem[];
  rows: BoardRow[];
  me?: BoardRow;
  total: number;
}

export interface ProblemOption {
  id: string;
  title: string;
  difficulty: string;
  course_title: string;
}

export const CONTEST_PHASE_LABEL: Record<ContestPhase, string> = {
  draft: "Draft",
  upcoming: "Upcoming",
  running: "Live",
  ended: "Ended",
};

export const CONTEST_SCORING_OPTIONS: { value: ContestScoring; label: string; description: string }[] = [
  { value: "icpc", label: "ICPC", description: "Most problems solved wins; ties go to the lowest time penalty (solve minute + 20 per wrong attempt)." },
  { value: "points", label: "Points", description: "Each problem has points; ties go to whoever reached the score first." },
];

export function problemLetter(position: number): string {
  return String.fromCharCode(65 + position);
}

export function formatContestTime(iso: string, timeZone: string | null): string {
  return new Date(iso).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short", timeZone: timeZone ?? undefined });
}
