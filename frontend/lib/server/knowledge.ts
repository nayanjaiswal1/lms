import "server-only";

import { apiGet } from "@/lib/server/api";

export type PointStatus = "new" | "learning" | "gap" | "stuck" | "taught" | "fixed" | "mastered" | "known" | "suppressed";

/** One topic's mastery (knowledge.Cluster). */
export interface KnowledgeCluster {
  k: string;
  n_pts: number;
  mastered: number;
  gaps: number;
  last_seen: string;
}

/** One thing the learner is tracked on (knowledge.PointState). */
export interface KnowledgePoint {
  concept_key: string;
  point_key: string;
  label: string;
  cluster_key: string;
  status: PointStatus;
  level: number;
  hits: number;
  misses: number;
  last_seen_at: string;
}

/** The server caps a points page at 200 (knowledge.maxPageSize). */
export const POINTS_PAGE_SIZE = 50;

export async function getKnowledgeClusters(): Promise<KnowledgeCluster[]> {
  return (await apiGet<KnowledgeCluster[] | null>("/api/knowledge/clusters")) ?? [];
}

/** One page of points plus whether another follows (asks for one extra row). */
export async function getKnowledgePoints(f: { cluster: string; status: string; offset: number }): Promise<{ points: KnowledgePoint[]; hasMore: boolean }> {
  const q = new URLSearchParams({ limit: String(POINTS_PAGE_SIZE + 1), offset: String(f.offset) });
  if (f.cluster) q.set("cluster", f.cluster);
  if (f.status) q.set("status", f.status);
  const rows = (await apiGet<KnowledgePoint[] | null>(`/api/knowledge/points?${q}`)) ?? [];
  return { points: rows.slice(0, POINTS_PAGE_SIZE), hasMore: rows.length > POINTS_PAGE_SIZE };
}
