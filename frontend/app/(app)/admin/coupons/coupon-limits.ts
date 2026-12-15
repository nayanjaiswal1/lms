import { z } from "zod";
import { toMajorUnits, toMinorUnits } from "@nayanjaiswal1/kit/lib/money";

export const couponLimitsShape = {
  min_purchase: z.coerce.number().min(0, "Cannot be negative.").optional(),
  max_per_user: z.coerce.number().int().min(1, "At least 1.").default(1),
};

export function limitsToPayload(v: { min_purchase?: number; max_per_user: number }, currency: string) {
  return {
    min_purchase_cents: v.min_purchase ? toMinorUnits(v.min_purchase, currency) : 0,
    max_per_user: v.max_per_user,
  };
}

export function limitsFromCoupon(c: { min_purchase_cents: number; max_per_user: number }, currency: string) {
  return {
    min_purchase: c.min_purchase_cents ? toMajorUnits(c.min_purchase_cents, currency) : undefined,
    max_per_user: c.max_per_user,
  };
}
