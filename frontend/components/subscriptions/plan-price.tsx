"use client";

import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { monthlyCents, offerFor, yearlySavingPercent } from "@/lib/subscriptions/plans";
import type { PlanOffer } from "@/lib/subscriptions/types";
import { usePlanInterval } from "@/lib/subscriptions/use-plan-interval";

export function PlanPrice({ offers }: { offers: PlanOffer[] }) {
  const [interval] = usePlanInterval();
  const offer = offerFor(offers, interval);
  if (!offer) return null;
  const saving = yearlySavingPercent(offers);
  const yearly = offer.interval === "year";
  return (
    <div className="flex flex-col gap-1">
      <p className="flex items-baseline gap-1.5">
        <span className="text-xl font-semibold tabular-nums">{formatMoney(monthlyCents(offer), offer.currency)}</span>
        <span className="text-sm text-muted-foreground">/month</span>
      </p>
      <p className="text-sm text-muted-foreground">
        {yearly ? `${formatMoney(offer.amount_cents, offer.currency)} billed yearly` : "Billed monthly"}
        {yearly && saving > 0 && `, ${saving}% less`}
        {offer.trial_days > 0 && ` · ${offer.trial_days}-day free trial`}
      </p>
    </div>
  );
}
