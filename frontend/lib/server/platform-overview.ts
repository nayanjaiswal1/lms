import "server-only";

import { apiGet } from "@/lib/server/api";

// Mirrors platformoverview.Overview (backend/internal/platformoverview/overview.go).
export interface PlatformOverview {
  queues: {
    open_tickets: number;
    open_content_reports: number;
    pending_access_requests: number;
    pending_change_requests: number;
  };
  growth: {
    signups_7d: number;
    signups_30d: number;
    active_users_7d: number;
    active_users_30d: number;
    active_orgs: number;
  };
  /** Null unless the caller is the platform owner. */
  ops: {
    failed_jobs_24h: number;
    last_backup_at: string | null;
    last_restore_drill_at: string | null;
  } | null;
}

export function getPlatformOverview(): Promise<PlatformOverview> {
  return apiGet<PlatformOverview>("/api/admin/platform/overview");
}
