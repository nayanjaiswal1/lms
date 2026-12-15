"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { startCheckoutAction, previewCouponAction } from "@/lib/mentoring/actions";
import type { CouponPreview } from "@/lib/server/mentoring";
import { useMoney } from "@nayanjaiswal1/kit/ui/currency-context";
import ROUTES from "@/lib/routes";
import { RazorpayScript, openRazorpayCheckout } from "@/components/shared/razorpay-checkout";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";

interface PurchaseCourseButtonProps {
  courseId: string;
  courseSlug: string;
  priceCents: number;
  title: string;
}

// eslint-plugin-boundaries feature graph, matching the existing
export function PurchaseCourseButton({ courseId, courseSlug, priceCents, title }: PurchaseCourseButtonProps) {
  const [pending, setPending] = useState(false);
  const [coupon, setCoupon] = useState<{ code: string; preview: CouponPreview | null }>({ code: "", preview: null });
  const router = useRouter();
  const money = useMoney();
  const focus = useFocusCheck();

  async function handleApplyCoupon() {
    if (!coupon.code.trim()) return;
    setPending(true);
    const result = await previewCouponAction(courseId, coupon.code.trim());
    setPending(false);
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

  async function handlePurchase() {
    setPending(true);
    if (!(await focus.confirm(title, "Buy"))) {
      setPending(false);
      return;
    }
    const result = await startCheckoutAction(courseId, {
      couponCode: coupon.code.trim() || undefined,
    });
    setPending(false);
    if (result.error || !result.data) {
      toast.error(result.error ?? "Could not start checkout.");
      return;
    }
    const session = result.data;
    if (session.status === "completed") {
      toast.success("Purchase complete. You're enrolled!");
      router.refresh();
      return;
    }
    if (session.redirect_url) {
      window.location.assign(session.redirect_url);
      return;
    }
    if (session.client_params) {
      openRazorpayCheckout(session.client_params, {
        onSuccess: () => router.push(ROUTES.courseCheckoutReturn(courseSlug)),
        onClose: () => {},
      });
      return;
    }
    toast.error("Checkout could not be started.");
  }

  const finalCents = coupon.preview ? coupon.preview.final_amount_cents : priceCents;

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
          onClick={handleApplyCoupon}
        >
          Apply
        </Button>
      </div>
      <Button className="w-full" disabled={pending} size="lg" onClick={handlePurchase}>
        {pending ? "Processing…" : `Buy for ${money(finalCents)}`}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </div>
  );
}
