import "server-only";

import { apiGet } from "@/lib/server/api";

export interface PathMistake {
  id: string;
  category: string;
  sub_topic: string;
  original_text: string;
  corrected_text: string;
  topic_tag: string | null;
  status: string;
}

const MISTAKE_LIMIT = 500;

export async function getPathMistakes(pathId: string): Promise<PathMistake[]> {
  const { entries } = await apiGet<{ entries: PathMistake[] | null }>(`/api/mistakes?path_id=${encodeURIComponent(pathId)}&limit=${MISTAKE_LIMIT}`);
  return entries ?? [];
}

export type WeakSpotView = "open" | "improving" | "resolved";

export interface WeakSpot {
  key: string;
  category: string;
  /** The point or topic the spot is about; the category is only its kind. */
  topic: string;
  total: number;
  open: number;
  status: string;
  first_seen: string;
  last_seen: string;
  subjects: string[];
  latest_id: string;
  original_text: string;
  corrected_text: string;
}

export const WEAK_SPOT_PAGE_SIZE = 30;

export async function getWeakSpots(opts: { view: WeakSpotView; offset: number }): Promise<{ spots: WeakSpot[]; has_more: boolean }> {
  const q = new URLSearchParams({ view: opts.view, limit: String(WEAK_SPOT_PAGE_SIZE), offset: String(opts.offset) });
  const data = await apiGet<{ spots: WeakSpot[] | null; has_more: boolean }>(`/api/mistakes/weak-spots?${q}`);
  return { spots: data.spots ?? [], has_more: data.has_more };
}
