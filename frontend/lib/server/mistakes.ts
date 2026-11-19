import "server-only";

import { apiGet } from "@/lib/server/api";

/** A mistake the user logged against one problem of a path. */
export interface PathMistake {
  id: string;
  category: string;
  sub_topic: string;
  original_text: string;
  corrected_text: string;
  topic_tag: string | null;
  status: string;
}

/** The server caps a list at 500 entries (mistakes.MaxListLimit). */
const MISTAKE_LIMIT = 500;

/** The mistakes logged on a path's problems, newest first. */
export async function getPathMistakes(pathId: string): Promise<PathMistake[]> {
  const { entries } = await apiGet<{ entries: PathMistake[] | null }>(`/api/mistakes?path_id=${encodeURIComponent(pathId)}&limit=${MISTAKE_LIMIT}`);
  return entries ?? [];
}

export type WeakSpotView = "open" | "improving" | "resolved";

/** One kind of mistake with every time it happened (mistakes.WeakSpot). */
export interface WeakSpot {
  key: string;
  category: string;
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

/** Page size of the weak-spots list; "Next"/"Previous" move the offset by this much. */
export const WEAK_SPOT_PAGE_SIZE = 30;

export async function getWeakSpots(opts: { view: WeakSpotView; offset: number }): Promise<{ spots: WeakSpot[]; has_more: boolean }> {
  const q = new URLSearchParams({ view: opts.view, limit: String(WEAK_SPOT_PAGE_SIZE), offset: String(opts.offset) });
  const data = await apiGet<{ spots: WeakSpot[] | null; has_more: boolean }>(`/api/mistakes/weak-spots?${q}`);
  return { spots: data.spots ?? [], has_more: data.has_more };
}
