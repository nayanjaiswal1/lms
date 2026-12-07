export type PointStatus = "new" | "learning" | "gap" | "stuck" | "taught" | "fixed" | "mastered" | "known" | "suppressed";

export interface KnowledgePoint {
  concept_key: string;
  point_key: string;
  label: string;
  question_id?: string;
  cluster_key: string;
  status: PointStatus;
  level: number;
  hits: number;
  misses: number;
  last_seen_at: string | null;
  due_at: string | null;
}
