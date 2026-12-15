import "server-only";

import { apiGetPage } from "@/lib/server/api";
import { type Page } from "@nayanjaiswal1/kit/lib/pagination";

export interface Coupon {
  id: string;
  code: string;
  description: string;
  discount_type: "percent" | "fixed";
  discount_value: number;
  max_discount_cents?: number;
  course_ids: string[];
  max_redemptions?: number;
  redeemed_count: number;
  min_purchase_cents: number;
  max_per_user: number;
  starts_at?: string;
  expires_at?: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export async function getCoupons(cursor?: string, includeInactive = true): Promise<Page<Coupon>> {
  const query = includeInactive ? "?include_inactive=true" : "";
  return apiGetPage<Coupon>(`/api/coupons${query}`, cursor);
}
