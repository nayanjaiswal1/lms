export interface WebhookEndpoint {
  id: string;
  url: string;
  description: string;
  events: string[];
  active: boolean;
  created_at: string;
  secret?: string;
}

export interface WebhookList {
  items: WebhookEndpoint[];
  events: string[];
}

export interface WebhookDelivery {
  id: string;
  event_id: string;
  event_type: string;
  status: "pending" | "succeeded" | "failed";
  attempts: number;
  next_attempt_at: string | null;
  response_status: number | null;
  last_error: string | null;
  delivered_at: string | null;
  created_at: string;
  payload: unknown;
}

export interface WebhookInput {
  url: string;
  description: string;
  events: string[];
  active: boolean;
}

export const WEBHOOK_EVENT_LABEL: Record<string, string> = {
  "enrollment.created": "Learner enrolled",
  "course.completed": "Course completed",
  "certificate.issued": "Certificate issued",
  "payment.completed": "Payment received",
  "payment.refunded": "Payment refunded",
  "webhook.test": "Test event",
};
