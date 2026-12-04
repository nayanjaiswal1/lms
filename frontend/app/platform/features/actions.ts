"use server";

import { apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { AdminOrgSummary } from "@/lib/orgs/types";

export async function loadMoreFeatureOrgsAction(search: string, cursor: string): Promise<ActionResult<Page<AdminOrgSummary>>> {
  const qs = search ? `?${new URLSearchParams({ search })}` : "";
  return apiActionPage<AdminOrgSummary>(`/api/admin/orgs${qs}`, cursor);
}
