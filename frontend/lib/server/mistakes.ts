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
