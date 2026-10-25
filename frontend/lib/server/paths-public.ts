import { cache } from "react";
import "server-only";

import { apiGetPublic } from "@/lib/server/api";
import type { LearningPath, PathItem } from "@/lib/server/paths";

// Anonymous reads of the roadmap Discover gallery: no cookies forwarded.
export async function listPublicRoadmapsAnon(): Promise<LearningPath[]> {
  try {
    return (await apiGetPublic<LearningPath[]>("/api/paths/discover", { revalidate: 60 })) ?? [];
  } catch {
    return [];
  }
}

interface PublicRoadmap {
  path: LearningPath;
  items: PathItem[];
}

// Same endpoint the signed-in detail page uses: the backend is auth-optional
// for is_public roadmaps (middleware.OptionalAuth), so no cookie means the
// read-only view.
export const getPublicRoadmapAnon = cache(async (slug: string): Promise<PublicRoadmap> => {
  return apiGetPublic<PublicRoadmap>(`/api/paths/${encodeURIComponent(slug)}/items`, { revalidate: 60 });
});
