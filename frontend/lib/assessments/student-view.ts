import type { AssessmentResult, AssignedAssessment } from "@/lib/assessments/types";

export interface ResultSection {
  key: string;
  source: AssessmentResult["source"];
  results: AssessmentResult[];
  passed: number;
}

export function groupResultsBySource(results: AssessmentResult[]): ResultSection[] {
  const sections = new Map<string, ResultSection>();
  for (const result of results) {
    const key = `${result.source.type}:${result.source.id ?? ""}`;
    const section = sections.get(key) ?? { key, source: result.source, results: [], passed: 0 };
    section.results.push(result);
    if (result.passed) section.passed += 1;
    sections.set(key, section);
  }
  return [...sections.values()];
}

export type AssignedState = "resume" | "evaluating" | "upcoming" | "closed" | "start" | "retake" | "exhausted";

const STATE_ORDER: AssignedState[] = ["resume", "start", "evaluating", "retake", "upcoming", "exhausted", "closed"];

export function assignedState(a: AssignedAssessment, now: number): AssignedState {
  if (a.active_attempt_id) return "resume";
  if (a.evaluating_attempt_id) return "evaluating";
  if (a.attempts_used >= a.max_attempts) return "exhausted";
  if (a.starts_at && now < Date.parse(a.starts_at)) return "upcoming";
  if (a.ends_at && now > Date.parse(a.ends_at)) return "closed";
  return a.attempts_used === 0 ? "start" : "retake";
}

export function sortAssigned(assessments: AssignedAssessment[], now: number): { assessment: AssignedAssessment; state: AssignedState }[] {
  const closesAt = (a: AssignedAssessment) => (a.ends_at ? Date.parse(a.ends_at) : Number.MAX_SAFE_INTEGER);
  return assessments
    .map((assessment) => ({ assessment, state: assignedState(assessment, now) }))
    .toSorted(
      (a, b) =>
        STATE_ORDER.indexOf(a.state) - STATE_ORDER.indexOf(b.state) || closesAt(a.assessment) - closesAt(b.assessment),
    );
}
