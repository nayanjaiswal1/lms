import "server-only";

import { apiGetPublic } from "@/lib/server/api";

export interface PresenceStats {
  /** False while fewer people are learning it than the privacy threshold; all numbers are then zero. */
  visible: boolean;
  visitors_month: number;
  learners: number;
  active_7d: number;
  /** Median learner progress, percent. */
  median_progress: number;
  /** Learners per progress bucket: up to 24%, 25-49%, 50-74%, 75-99%, done. */
  buckets: number[];
}

/** Community stats of a public subject, or null when they can't be loaded (the page then omits the strip). */
export async function getPresenceStats(kind: string, ref: string): Promise<PresenceStats | null> {
  try {
    return await apiGetPublic<PresenceStats>(`/api/public/presence/${kind}/${encodeURIComponent(ref)}`, { revalidate: 600 });
  } catch {
    return null;
  }
}
