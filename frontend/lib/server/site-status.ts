import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import type { AdminSiteStatus, SiteStatus } from "@/lib/site-status";

export async function getSiteStatus(): Promise<SiteStatus | null> {
  try {
    return await apiGetPublic<SiteStatus>("/api/public/site-status", { revalidate: 30 });
  } catch {
    return null;
  }
}

export async function getAdminSiteStatus(): Promise<AdminSiteStatus> {
  return apiGet<AdminSiteStatus>("/api/admin/site-status");
}
