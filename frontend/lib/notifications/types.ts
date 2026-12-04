type NotificationPriority = "low" | "normal" | "high";

export interface Notification {
  id: string;
  org_id: string;
  user_id: string;
  type: string;
  title: string;
  body: string | null;
  link_url: string | null;
  entity_type: string | null;
  entity_id: string | null;
  actor_user_id: string | null;
  priority: NotificationPriority;
  dedupe_key: string;
  read_at: string | null;
  created_at: string;
}

export interface ListView {
  notifications: Notification[];
}

export interface UnreadCountView {
  unread_count: number;
}
