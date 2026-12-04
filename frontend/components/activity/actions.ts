"use server";

import { apiActionEntriesPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { ActivityEntry } from "@/lib/server/activity";

export async function loadMoreActivityAction(cursor: string): Promise<ActionResult<Page<ActivityEntry>>> {
  return apiActionEntriesPage<ActivityEntry>("/api/activity", cursor);
}
