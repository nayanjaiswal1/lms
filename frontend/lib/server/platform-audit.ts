import "server-only";

import { apiGet } from "@/lib/server/api";
import type { PlatformAuditFilters, PlatformAuditPage } from "@/lib/platform-audit";

const AUDIT_PAGE_SIZE = 50;

/** One keyset page of the platform audit log, newest first (platform owner only). */
export async function getPlatformAuditLog(filters: PlatformAuditFilters): Promise<PlatformAuditPage> {
  const qs = new URLSearchParams({ limit: String(AUDIT_PAGE_SIZE) });
  for (const [key, value] of Object.entries(filters)) {
    if (value) qs.set(key, value);
  }
  return apiGet<PlatformAuditPage>(`/api/admin/audit-log?${qs.toString()}`);
}

/** Distinct action names, for the filter dropdown. */
export async function getPlatformAuditActions(): Promise<string[]> {
  const { actions } = await apiGet<{ actions: string[] }>("/api/admin/audit-log/actions");
  return actions;
}
