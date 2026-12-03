export const EMAIL_SEARCH_MAX = 200;

/** Delivery statuses (mirrors email_log.status), in lifecycle order. */
export const EMAIL_STATUS_OPTIONS = [
  { value: "queued", label: "Queued" },
  { value: "sent", label: "Sent" },
  { value: "delivered", label: "Delivered" },
  { value: "bounced", label: "Bounced" },
  { value: "complained", label: "Complained" },
  { value: "failed", label: "Failed" },
  { value: "suppressed", label: "Suppressed" },
] as const;

export const EMAIL_CATEGORY_OPTIONS = [
  { value: "transactional", label: "Transactional" },
  { value: "marketing", label: "Marketing" },
  { value: "broadcast", label: "Broadcast" },
] as const;

export function emailStatusLabel(status: string): string {
  return EMAIL_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? status;
}

export function emailStatusVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
  if (status === "delivered") return "default";
  if (status === "bounced" || status === "complained" || status === "failed") return "destructive";
  if (status === "suppressed") return "secondary";
  return "outline";
}

const REASON_LABELS: Record<string, string> = {
  hard_bounce: "Hard bounce",
  complaint: "Spam complaint",
  manual: "Added by staff",
  unsubscribe: "Unsubscribed",
};

export function suppressionReasonLabel(reason: string): string {
  return REASON_LABELS[reason] ?? reason;
}

/** `GET /api/admin/platform/email/log` row. */
export interface PlatformEmail {
  id: string;
  org_id: string | null;
  org_name: string | null;
  to_email: string;
  category: string;
  template_key: string;
  subject: string;
  provider: string | null;
  provider_message_id: string | null;
  status: string;
  error: string | null;
  created_at: string;
  sent_at: string | null;
  updated_at: string;
  /** True for a failed email whose job can be re-queued. */
  resendable: boolean;
}

/** `GET /api/admin/platform/email/suppressions` row. */
export interface EmailSuppression {
  id: string;
  org_id: string | null;
  org_name: string | null;
  email: string;
  reason: string;
  created_at: string;
}
