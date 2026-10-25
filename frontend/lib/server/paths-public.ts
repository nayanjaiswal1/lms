import { cache } from "react";
import "server-only";

import { apiGetPublic } from "@/lib/server/api";
import type { LearningPath, PathItem } from "@/lib/server/paths";

// Anonymous reads (no cookies forwarded) behind the signed-out /paths catalogue and /paths/<slug> guest view.
export async function listPublicRoadmapsAnon(): Promise<LearningPath[]> {
  try {
    return (await apiGetPublic<LearningPath[]>("/api/paths/discover", { revalidate: 60 })) ?? [];
  } catch {
    return [];
  }
}

/** The system lists anyone may open without signing in. */
export async function listPublicListsAnon(): Promise<LearningPath[]> {
  try {
    return (await apiGetPublic<LearningPath[]>("/api/paths/catalog", { revalidate: 60 })) ?? [];
  } catch {
    return [];
  }
}

interface PublicPath {
  path: LearningPath;
  items: PathItem[];
}

// Same endpoint the signed-in detail page uses: the backend is auth-optional for a public roadmap or system
// list (middleware.OptionalAuth), so no cookie means the read-only view. Throws for anything not public.
export const getPublicPathAnon = cache(async (slug: string): Promise<PublicPath> => {
  return apiGetPublic<PublicPath>(`/api/paths/${encodeURIComponent(slug)}/items`, { revalidate: 60 });
});
