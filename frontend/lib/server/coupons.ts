import "server-only";

import { apiGet } from "@/lib/server/api";
import { withCursor, type Page } from "@/lib/pagination";

// Coupon mirrors coupons.Coupon's JSON shape (backend/internal/coupons/handler.go
// couponResponse) — course discount codes, admin-managed.
export interface Coupon {
  id: string;
  code: string;
  description: string;
  discount_type: "percent" | "fixed";
  discount_value: number;
  max_discount_cents?: number;
  // Empty array = valid for any paid course in the org; one or more =
  // restricted to exactly those courses.
  course_ids: string[];
  max_redemptions?: number;
  redeemed_count: number;
  starts_at?: string;
  expires_at?: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export async function getCoupons(cursor?: string, includeInactive = true): Promise<Page<Coupon>> {
  const query = includeInactive ? "?include_inactive=true" : "";
  return apiGet<Page<Coupon>>(withCursor(`/api/coupons${query}`, cursor));
}
