import "server-only";

import { apiGet } from "@/lib/server/api";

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
  last_seen_at: string;
}

export const POINTS_PAGE_SIZE = 50;

export async function getKnowledgePoints(f: { status: string; offset: number }): Promise<{ points: KnowledgePoint[]; hasMore: boolean }> {
  const q = new URLSearchParams({ limit: String(POINTS_PAGE_SIZE + 1), offset: String(f.offset) });
  if (f.status) q.set("status", f.status);
  const rows = (await apiGet<KnowledgePoint[] | null>(`/api/knowledge/points?${q}`)) ?? [];
  return { points: rows.slice(0, POINTS_PAGE_SIZE), hasMore: rows.length > POINTS_PAGE_SIZE };
}
