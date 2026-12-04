import { cache } from "react";
import "server-only";

import { apiGetPublic } from "@/lib/server/api";
import type { LearningPath, PathItem } from "@/lib/server/paths";

export async function listDiscoverPathsAnon(): Promise<LearningPath[]> {
  try {
    return (await apiGetPublic<LearningPath[]>("/api/paths/discover", { revalidate: 60 })) ?? [];
  } catch {
    return [];
  }
}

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

export const getPublicPathAnon = cache(async (slug: string): Promise<PublicPath> => {
  return apiGetPublic<PublicPath>(`/api/paths/${encodeURIComponent(slug)}/items`, { revalidate: 60 });
});
