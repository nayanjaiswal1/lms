interface PlatformAuditRow {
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
