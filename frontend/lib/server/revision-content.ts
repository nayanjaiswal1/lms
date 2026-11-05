import "server-only";

import type { JSONContent } from "@tiptap/react";
import { apiAction } from "@/lib/server/api";

// Null means no revision document has been written for the course yet.
export async function getRevisionContent(courseID: string): Promise<JSONContent | null> {
  const res = await apiAction<{ content: JSONContent }>("GET", `/api/courses/${courseID}/revision-content`);
  if (res.status === 404) return null;
  if (!res.ok || !res.data) throw new Error(res.error ?? "Could not load the revision content.");
  return res.data.content;
}
