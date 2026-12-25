"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { RazorpayScript, openRazorpayCheckout } from "@/components/shared/razorpay-checkout";
import ROUTES from "@/lib/routes";
import { startSubscriptionAction } from "@/lib/subscriptions/actions";
import { CHECKOUT_DONE, offerFor } from "@/lib/subscriptions/plans";
import type { PlanOffer, SubscriptionAccount } from "@/lib/subscriptions/types";
import { usePlanInterval } from "@/lib/subscriptions/use-plan-interval";

export function SubscribeButton({ account, offers }: { account: SubscriptionAccount; offers: PlanOffer[] }) {
  const [interval] = usePlanInterval();
  const [pending, start] = useTransition();
  const router = useRouter();
  const offer = offerFor(offers, interval);
  if (!offer) return null;

  const subscribe = () =>
    start(async () => {
      const { data, error } = await startSubscriptionAction(account, { tier_id: offer.tier_id, interval: offer.interval, currency: offer.currency });
      if (data?.redirect_url) {
        window.location.assign(data.redirect_url);
      } else if (data?.client_params) {
        openRazorpayCheckout(data.client_params, {
          onSuccess: () => router.push(`${account === "org" ? ROUTES.ORG_SETTINGS_USAGE : ROUTES.BILLING}?checkout=${CHECKOUT_DONE}`),
          onClose: () => {},
        });
      } else {
        toast.error(error ?? "Checkout could not be started.");
      }
    });

  return (
    <>
      <RazorpayScript />
      <Button className="mt-auto w-full" disabled={pending} onClick={subscribe}>
        {pending ? "Starting checkout…" : offer.trial_days > 0 ? `Try ${offer.tier_name} free` : `Choose ${offer.tier_name}`}
      </Button>
    </>
  );
}
