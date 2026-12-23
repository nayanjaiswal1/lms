import "server-only";

import { apiGet } from "@/lib/server/api";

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
    active_users_1d: number;
    active_users_7d: number;
    active_users_30d: number;
    active_orgs: number;
  };
  ops: {
    failed_jobs_24h: number;
    last_backup_at: string | null;
    last_restore_drill_at: string | null;
  } | null;
}

export function getPlatformOverview(): Promise<PlatformOverview> {
  return apiGet<PlatformOverview>("/api/admin/platform/overview");
}

export const PLATFORM_QUEUE_KINDS = ["tickets", "reports"] as const;
export type PlatformQueueKind = (typeof PLATFORM_QUEUE_KINDS)[number];

export interface PlatformQueueItem {
  id: string;
  org_id: string;
  org_name: string;
  title: string;
  detail: string;
  status: string;
  created_at: string;
}

export interface PlatformQueuePage {
  items: PlatformQueueItem[];
  next_cursor?: string;
}

export function getPlatformQueue(kind: PlatformQueueKind, cursor?: string): Promise<PlatformQueuePage> {
  const qs = cursor ? `?${new URLSearchParams({ cursor })}` : "";
  return apiGet<PlatformQueuePage>(`/api/admin/platform/queues/${kind}${qs}`);
}
