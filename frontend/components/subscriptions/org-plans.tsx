import { PlanIntervalToggle } from "@/components/subscriptions/plan-interval-toggle";
import { PlanPrice } from "@/components/subscriptions/plan-price";
import { SubscribeButton } from "@/components/subscriptions/subscribe-button";
import { bestYearlySaving, hasBothIntervals, offersOf } from "@/lib/subscriptions/plans";
import type { PlanOffer } from "@/lib/subscriptions/types";

export function OrgPlans({ offers }: { offers: PlanOffer[] }) {
  const tiers = [...new Map(offers.map((o) => [o.tier_id, o.tier_name]))];
  return (
    <section aria-labelledby="org-plans" className="space-y-4">
      <h2 className="section-title" id="org-plans">Upgrade your organization</h2>
      {hasBothIntervals(offers) && <PlanIntervalToggle saving={bestYearlySaving(offers)} />}
      <div className="grid-responsive">
        {tiers.map(([id, name]) => (
          <article className="card-base flex flex-col gap-4 p-6" key={id}>
            <h3 className="text-lg font-semibold">{name}</h3>
            <PlanPrice offers={offersOf(offers, id)} />
            <SubscribeButton account="org" offers={offersOf(offers, id)} />
          </article>
        ))}
      </div>
    </section>
  );
}
