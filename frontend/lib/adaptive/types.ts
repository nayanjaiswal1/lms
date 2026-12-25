export interface Recommendation {
  kind: "challenge" | "review" | "lesson" | "course";
  id: string;
  title: string;
  reason: string;
  difficulty?: string;
  course_slug?: string;
  module_id?: string;
  path_slug?: string;
  done: boolean;
}

export interface PlacementStatus {
  available: boolean;
  adaptive: boolean;
  percentage: number | null;
  level: string | null;
  taken_at: string | null;
  retake_at: string | null;
  topics: { tag: string; correct: number; total: number }[];
  skippable: { topic_tag: string; title: string; topic: string }[];
  estimated_minutes: number;
}

export interface PlacementQuestion {
  id: string;
  prompt: string;
  multiple: boolean;
  options: { id: string; text: string }[];
}

export interface PlacementSettings {
  expert: number;
  advanced: number;
  intermediate: number;
  cooldown_days: number;
}
