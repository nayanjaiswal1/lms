import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { AIDraft } from "./types";

export async function isAIDraftingAvailable(): Promise<boolean> {
  return (await apiGet<{ available: boolean }>("/api/ai-drafts/status")).available;
}

export function getAIDrafts(): Promise<Page<AIDraft>> {
  return apiGetPage<AIDraft>("/api/ai-drafts");
}

export function getAIDraft(id: string): Promise<AIDraft> {
  return apiGet<AIDraft>(`/api/ai-drafts/${id}`);
}
