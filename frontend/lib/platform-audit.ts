/** One row of GET /api/admin/audit-log (platform_audit_logs joined to its actor). */
export interface PlatformAuditRow {
  id: number;
  actor_id: string;
  actor_name: string | null;
  actor_email: string | null;
  action: string;
  target_type: string | null;
  target_id: string | null;
  before_state: Record<string, unknown> | null;
  after_state: Record<string, unknown> | null;
  created_at: string;
}

export interface PlatformAuditPage {
  items: PlatformAuditRow[];
  next_cursor?: string;
}

/** Filters the audit-log page accepts, all optional; names match the backend query params. */
export interface PlatformAuditFilters {
  actor?: string;
  action?: string;
  target_type?: string;
  target_id?: string;
  from?: string;
  to?: string;
  cursor?: string;
}

export const AUDIT_FILTER_KEYS = ["actor", "action", "target_type", "target_id", "from", "to"] as const;
