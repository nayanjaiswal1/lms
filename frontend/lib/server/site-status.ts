import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import type { AdminSiteStatus, SiteStatus } from "@/lib/site-status";

/** The public banner and maintenance state; null when the backend cannot be reached, so a notice never breaks a page. */
export async function getSiteStatus(): Promise<SiteStatus | null> {
  try {
    // Short cache: a banner window opening or closing shows within half a minute.
    return await apiGetPublic<SiteStatus>("/api/public/site-status", { revalidate: 30 });
  } catch {
    return null;
  }
}

/** The editor's view (platform owner): the saved banner, including a scheduled one. */
export async function getAdminSiteStatus(): Promise<AdminSiteStatus> {
  return apiGet<AdminSiteStatus>("/api/admin/site-status");
}
