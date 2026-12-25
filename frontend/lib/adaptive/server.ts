import "server-only";

import { apiGet } from "@/lib/server/api";
import type { PlacementSettings, PlacementStatus, Recommendation } from "./types";

export async function getRecommendations(): Promise<Recommendation[]> {
  return (await apiGet<{ items: Recommendation[] }>("/api/me/recommendations")).items;
}

export function getPlacement(pathId: string): Promise<PlacementStatus> {
  return apiGet<PlacementStatus>(`/api/paths/${pathId}/placement`);
}

export function getPlacementSettings(): Promise<PlacementSettings> {
  return apiGet<PlacementSettings>("/api/org/placement-settings");
}
