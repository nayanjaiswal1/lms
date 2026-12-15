import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { FlagStatus, SimilarityFlag, SimilarityFlagDetail } from "@/lib/integrity/types";

export async function getSimilarityFlags(status: FlagStatus, cursor?: string): Promise<Page<SimilarityFlag>> {
  return apiGetPage<SimilarityFlag>(`/api/similarity-flags?status=${status}`, cursor);
}

export async function getSimilarityFlag(id: string): Promise<SimilarityFlagDetail> {
  return apiGet<SimilarityFlagDetail>(`/api/similarity-flags/${encodeURIComponent(id)}`);
}
