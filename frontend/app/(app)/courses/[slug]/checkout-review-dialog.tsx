"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useMoney } from "@nayanjaiswal1/kit/ui/currency-context";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { BillingProfileForm } from "@/components/billing/billing-profile-form";
import { percent } from "@/lib/billing/types";
import type { useCourseCheckout } from "./use-course-checkout";

export function CheckoutReviewDialog({ checkout }: { checkout: ReturnType<typeof useCourseCheckout> }) {
  const money = useMoney();
  const { options, quote, pending, start, pay, cancel } = checkout;
  if (!options || !quote) return null;
  return (
    <Dialog open onOpenChange={(open) => !open && cancel()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{quote.needs_address ? "Billing address" : "Check your order"}</DialogTitle>
          <DialogDescription>{quote.needs_address ? "We need it to work out the tax and write your invoice." : "Tax depends on your billing address."}</DialogDescription>
        </DialogHeader>
        {quote.needs_address ? (
          <BillingProfileForm initial={null} onSaved={() => void start(options)} />
        ) : (
          <>
            <dl className="grid grid-cols-[1fr_auto] gap-2 text-sm tabular-nums">
              <dt>Price</dt>
              <dd>{money(quote.subtotal_cents)}</dd>
              <dt>{quote.tax_name} ({percent(quote.rate_bp)})</dt>
              <dd>{money(quote.tax_cents)}</dd>
              <dt className="font-medium">Total</dt>
              <dd className="font-medium">{money(quote.total_cents)}</dd>
            </dl>
            <Button disabled={pending} onClick={() => void pay(options)}>{pending ? "Processing…" : `Pay ${money(quote.total_cents)}`}</Button>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
