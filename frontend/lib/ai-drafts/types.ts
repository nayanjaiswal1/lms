export type DraftKind = "questions" | "coding" | "outline" | "lab";
export type Difficulty = "beginner" | "intermediate" | "advanced" | "expert";

export interface DraftRequest {
  kind: DraftKind;
  topic: string;
  module_id: string;
  difficulty: Difficulty;
  language: string;
  count: number;
}

export interface QuestionsContent {
  questions: {
    title: string;
    prompt: string;
    difficulty: string;
    multiple: boolean;
    options: { id?: string; text: string; is_correct: boolean }[];
    explanation: string;
    tags: string[] | null;
  }[];
}

export interface CodingContent {
  title: string;
  prompt: string;
  difficulty: string;
  language: string;
  starter_code: string;
  solution: string;
  test_cases: { stdin: string; expected: string; hidden: boolean }[];
  hints: string[] | null;
  tags: string[] | null;
}

export interface OutlineContent {
  title: string;
  description: string;
  difficulty: string;
  sections: { title: string; lessons: { title: string; summary: string; estimated_minutes: number }[] }[];
}

export interface LabContent {
  title: string;
  difficulty: string;
  setup_script: string;
  tasks: { key: string; title: string; description: string; points: number; hint: string; verification_script: string; solution_script: string }[];
}

type DraftContent =
  | { kind: "questions"; content: QuestionsContent }
  | { kind: "coding"; content: CodingContent }
  | { kind: "outline"; content: OutlineContent }
  | { kind: "lab"; content: LabContent };

export type AIDraft = DraftContent & {
  id: string;
  request: DraftRequest;
  can_undo: boolean;
  warnings: string[];
  flagged: boolean;
  status: "review" | "published";
  result: { question_ids?: string[]; course_id?: string; course_slug?: string } | null;
  created_at: string;
  updated_at: string;
};

export const KIND_LABELS: Record<DraftKind, string> = {
  questions: "Multiple choice questions",
  coding: "Coding challenge",
  outline: "Course outline",
  lab: "Lab",
};
