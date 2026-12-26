import type { Metadata } from "next";

import { requirePlatformOwner } from "@/lib/server/auth";
import { getSubscriptionAdmin, getSubscriptionReport } from "@/lib/server/subscriptions";
import { MetricsReport } from "./metrics-report";
import { PlanPrices } from "./plan-prices";
import { RoutingForm } from "./routing-form";
import { SettingsForm } from "./settings-form";
import { TrialForm } from "./trial-form";

export const metadata: Metadata = { title: "Subscriptions · Platform" };
export const dynamic = "force-dynamic";

export default async function PlatformSubscriptionsPage() {
  await requirePlatformOwner();
  const [admin, report] = await Promise.all([getSubscriptionAdmin(), getSubscriptionReport()]);
  const sold = admin.plans.filter((plan) => admin.prices.some((price) => price.tier_id === plan.tier_id));
  return (
    <div className="space-y-10">
      <MetricsReport report={report} />
      <section aria-labelledby="selling" className="space-y-4">
        <h2 className="section-title" id="selling">Selling</h2>
        <SettingsForm hasPrices={admin.prices.length > 0} settings={admin.settings} />
      </section>
      <section aria-labelledby="prices" className="space-y-4">
        <div className="space-y-1">
          <h2 className="section-title" id="prices">Plan prices</h2>
          <p className="text-sm text-muted-foreground">
            Create a monthly or yearly price in the gateway, then add its id here. The amount, currency and interval are read from the gateway. Removing a price stops new sales; people already on it keep it.
          </p>
        </div>
        <PlanPrices gateways={admin.gateways} plans={admin.plans} prices={admin.prices} />
      </section>
      <section aria-labelledby="trials" className="space-y-4">
        <div className="space-y-1">
          <h2 className="section-title" id="trials">Free trials</h2>
          <p className="text-sm text-muted-foreground">Days before the first charge. Each person or organization gets one trial. Use 0 for no trial.</p>
        </div>
        {sold.length === 0 ? (
          <p className="text-sm text-muted-foreground">Add a plan price first.</p>
        ) : (
          <ul className="grid-responsive">
            {sold.map((plan) => <TrialForm key={plan.tier_id} plan={plan} />)}
          </ul>
        )}
      </section>
      <section aria-labelledby="routing" className="space-y-4">
        <div className="space-y-1">
          <h2 className="section-title" id="routing">Gateway rules</h2>
          <p className="text-sm text-muted-foreground">
            These rules choose the gateway for courses, session packs and subscriptions. The first matching rule is used, and the next matching ones are backups when a gateway is down or not configured. An empty list means any.
          </p>
        </div>
        <RoutingForm gateways={admin.gateways} rules={admin.routing.rules} />
      </section>
    </div>
  );
}
