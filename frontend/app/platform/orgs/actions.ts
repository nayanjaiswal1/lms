"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { PlatformOrgSummary } from "@/lib/platform-orgs";

export async function loadMorePlatformOrgsAction(
  query: string,
  cursor: string,
): Promise<ActionResult<Page<PlatformOrgSummary>>> {
  return apiActionPage<PlatformOrgSummary>(`/api/admin/platform/orgs${query ? `?${query}` : ""}`, cursor);
}
