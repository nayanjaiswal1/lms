import "server-only";

import { apiGetPublic } from "@/lib/server/api";

export interface PresenceStats {
  visible: boolean;
  visitors_month: number;
  learners: number;
  active_7d: number;
  median_progress: number;
  buckets: number[];
}

export async function getPresenceStats(kind: string, ref: string): Promise<PresenceStats | null> {
  try {
    return await apiGetPublic<PresenceStats>(`/api/public/presence/${kind}/${encodeURIComponent(ref)}`, { revalidate: 600 });
  } catch {
    return null;
  }
}
