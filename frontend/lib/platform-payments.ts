export const PAYMENT_SEARCH_MAX = 200;

/** Purchase statuses, in lifecycle order (mirrors purchases.status). */
export const PURCHASE_STATUS_OPTIONS = [
  { value: "pending", label: "Pending" },
  { value: "completed", label: "Completed" },
  { value: "failed", label: "Failed" },
  { value: "refunding", label: "Refunding" },
  { value: "refunded", label: "Refunded" },
] as const;

export const PAYMENT_PROVIDER_OPTIONS = [
  { value: "razorpay", label: "Razorpay" },
  { value: "stripe", label: "Stripe" },
  { value: "stub", label: "Stub" },
] as const;

export const EVENT_FILTER_OPTIONS = [
  { value: "failed", label: "Failed" },
  { value: "duplicate", label: "Delivered twice" },
  { value: "all", label: "All" },
] as const;
type EventFilter = (typeof EVENT_FILTER_OPTIONS)[number]["value"];

export const REVENUE_GRANULARITY_OPTIONS = [
  { value: "day", label: "By day" },
  { value: "week", label: "By week" },
] as const;
type RevenueGranularity = (typeof REVENUE_GRANULARITY_OPTIONS)[number]["value"];

export const REVENUE_RANGE_OPTIONS = [
  { value: "30", label: "Last 30 days" },
  { value: "90", label: "Last 90 days" },
  { value: "365", label: "Last 12 months" },
] as const;

export function purchaseStatusLabel(status: string): string {
  return PURCHASE_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? status;
}

export function purchaseStatusVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
  if (status === "completed") return "default";
  if (status === "failed" || status === "refunding") return "destructive";
  if (status === "refunded") return "secondary";
  return "outline";
}

/** A purchase an operator may still refund: paid, or a refund that stopped part-way. */
export function isRefundable(status: string): boolean {
  return status === "completed" || status === "refunding";
}

export function productLabel(productType: string): string {
  return productType === "session_pack" ? "Session pack" : "Course";
}

/** `GET /api/admin/platform/payments/purchases` row. Amounts are minor units (paise). */
export interface PlatformPurchase {
  id: string;
  org_id: string;
  org_name: string;
  user_id: string;
  user_email: string;
  product_type: string;
  product_name: string;
  amount_cents: number;
  discount_cents: number;
  currency: string;
  provider: string;
  provider_ref: string;
  payment_ref: string | null;
  status: string;
  created_at: string;
  purchased_at: string;
  refunded_at: string | null;
}

/** One gateway delivery (a `payment_events` row). */
export interface PlatformPaymentEvent {
  id: string;
  provider: string;
  event_id: string;
  event_type: string;
  provider_ref: string | null;
  purchase_id: string | null;
  received_at: string;
  processed_at: string | null;
  error: string | null;
  delivery_count: number;
  replayable: boolean;
}

/** `GET /api/admin/platform/payments/purchases/{id}`. */
export interface PlatformPurchaseDetail extends PlatformPurchase {
  events: PlatformPaymentEvent[];
}

interface RevenuePoint {
  bucket: string;
  currency: string;
  gross_cents: number;
  refund_cents: number;
  net_cents: number;
  sales: number;
  refunds: number;
}

/** `GET /api/admin/platform/payments/revenue`. */
export interface RevenueReport {
  by: RevenueGranularity;
  days: number;
  items: RevenuePoint[];
}

/** What a replay leaves the event with: empty `error` means it applied. */
export interface ReplayResult {
  error: string;
}

export interface RefundResult {
  status: string;
  already_refunded: boolean;
}

/** One-line state of an event, for the webhook tables. */
export function eventState(e: PlatformPaymentEvent): { label: string; variant: "default" | "secondary" | "destructive" | "outline" } {
  if (e.error) return { label: "Failed", variant: "destructive" };
  if (!e.processed_at) return { label: "Unprocessed", variant: "outline" };
  return { label: "Applied", variant: "secondary" };
}
