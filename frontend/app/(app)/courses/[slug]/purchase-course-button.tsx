"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { previewCouponAction } from "@/lib/mentoring/actions";
import type { CouponPreview } from "@/lib/server/mentoring";
import { useMoney } from "@nayanjaiswal1/kit/ui/currency-context";
import { RazorpayScript } from "@/components/shared/razorpay-checkout";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { CheckoutReviewDialog } from "./checkout-review-dialog";
import { GiftCourseButton } from "./gift-course-button";
import { useCourseCheckout } from "./use-course-checkout";

interface PurchaseCourseButtonProps {
  courseId: string;
  courseSlug: string;
  priceCents: number;
  fullPriceCents?: number;
  title: string;
}

// eslint-plugin-boundaries feature graph, matching the existing
export function PurchaseCourseButton({ courseId, courseSlug, priceCents, fullPriceCents = priceCents, title }: PurchaseCourseButtonProps) {
  const checkout = useCourseCheckout(courseId, courseSlug);
  const [applying, startApplying] = useTransition();
  const pending = applying || checkout.pending;
  const [coupon, setCoupon] = useState<{ code: string; preview: CouponPreview | null }>({ code: "", preview: null });
  const money = useMoney();
  const focus = useFocusCheck();

  async function applyCoupon() {
    if (!coupon.code.trim()) return;
    const result = await previewCouponAction(courseId, coupon.code.trim());
    if (result.error || !result.data) {
      toast.error(result.error ?? "Invalid coupon code.");
      setCoupon((c) => ({ ...c, preview: null }));
      return;
    }
    const preview = result.data;
    setCoupon((c) => ({ ...c, preview }));
    if (preview.regional_price_wins) {
      toast.info(`Your regional price of ${money(preview.final_amount_cents)} is lower than this coupon, so it applies instead.`);
      return;
    }
    toast.success(`Coupon applied — ${money(preview.final_amount_cents)}`);
  }

  const finalCents = coupon.preview ? coupon.preview.final_amount_cents : priceCents;

  async function handlePurchase() {
    if (!(await focus.confirm(title, "Buy"))) return;
    await checkout.start({ priceCents: finalCents, couponCode: coupon.code.trim() || undefined });
  }

  return (
    <div className="flex flex-col gap-3">
      <RazorpayScript />
      <div className="stack-sm">
        <Input
          disabled={pending || Boolean(coupon.preview)}
          placeholder="Coupon code"
          value={coupon.code}
          onChange={(e) => setCoupon({ code: e.target.value, preview: null })}
        />
        <Button
          disabled={pending || !coupon.code.trim() || Boolean(coupon.preview)}
          type="button"
          variant="outline"
          onClick={() => startApplying(applyCoupon)}
        >
          Apply
        </Button>
      </div>
      <Button className="w-full" disabled={pending} size="lg" onClick={handlePurchase}>
        {pending ? "Processing…" : `Buy for ${money(finalCents)}`}
      </Button>
      <GiftCourseButton disabled={pending} priceCents={fullPriceCents} onStart={checkout.start} />
      <CheckoutReviewDialog checkout={checkout} />
      <FocusCheckDialog {...focus.dialog} />
    </div>
  );
}
