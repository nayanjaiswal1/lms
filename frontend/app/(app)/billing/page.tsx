import type { Metadata } from "next";
import Link from "next/link";
import { Check, Circle, Lock, Sparkles } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyUsage } from "@/lib/server/entitlements";
import { CheckoutNotice } from "@/components/subscriptions/checkout-notice";
import { PlanIntervalToggle } from "@/components/subscriptions/plan-interval-toggle";
import { PlanPrice } from "@/components/subscriptions/plan-price";
import { SubscribeButton } from "@/components/subscriptions/subscribe-button";
import { SubscriptionPanel } from "@/components/subscriptions/subscription-panel";
import { getSubscription } from "@/lib/server/subscriptions";
import { bestYearlySaving, CHECKOUT_DONE, hasBothIntervals, offersOf } from "@/lib/subscriptions/plans";
import type { PlanOffer } from "@/lib/subscriptions/types";
import { getPublicPricingTiers, type PricingTier } from "@/lib/server/pricing";
import { FEATURE_META, INTERFACE_OPTIONS, type Feature, type LockedFeatureInfo } from "@/lib/features";

export const metadata: Metadata = {
  title: "Billing & Plans",
  description: "Your plan, entitlements, and usage.",
};

interface BillingPageProps {
  searchParams: Promise<{ feature?: string; checkout?: string }>;
}

export default async function BillingPage({ searchParams }: BillingPageProps) {
  const { feature, checkout } = await searchParams;
  const [{ entitlements, lockedInfo }, myUsage, tiers, { subscription, offers }] = await Promise.all([
    getFeatureConfig(),
    getMyUsage(),
    getPublicPricingTiers("individual"),
    getSubscription("me"),
  ]);
  const highlighted = feature && feature in FEATURE_META ? (feature as Feature) : undefined;
  const planFeatures = entitlements.filter((f) => !INTERFACE_OPTIONS.has(f));
  const lockedFeatures = (Object.entries(lockedInfo) as [Feature, LockedFeatureInfo][]).filter(([f]) => !INTERFACE_OPTIONS.has(f));

  return (
    <div>
      <header className="mb-6 space-y-1">
        <h2 className="section-title text-foreground">Billing &amp; Plans</h2>
        <p className="text-sm text-muted-foreground">Your plan, entitlements, and usage.</p>
      </header>

      {highlighted && (
        <IconMessage
          className="ai-surface mb-6 rounded-md px-4 py-3 text-ai"
          icon={Sparkles}
          tone="ai"
          variant="plain"
        >
          <span className="font-medium">{FEATURE_META[highlighted].label}</span>
          {entitlements.includes(highlighted)
            ? " is included in your account. See below."
            : ` is not included in your current plan. ${lockedInfo[highlighted]?.reason ?? ""}`}
        </IconMessage>
      )}

      {subscription && (
        <div className="mb-6">
          <SubscriptionPanel account="me" subscription={subscription} />
        </div>
      )}
      {!subscription && checkout === CHECKOUT_DONE && (
        <div className="mb-6">
          <CheckoutNotice />
        </div>
      )}
      {hasBothIntervals(offers) && (
        <div className="mb-6">
          <PlanIntervalToggle saving={bestYearlySaving(offers)} />
        </div>
      )}

      <section className="grid-responsive">
        {tiers.map((tier, i) => (
          <PlanCard
            current={tier.id === myUsage.tier_id}
            included={i < tiers.findIndex((t) => t.id === myUsage.tier_id)}
            key={tier.id}
            offers={offersOf(offers, tier.id)}
            subscribed={subscription !== null}
            tier={tier}
          />
        ))}
      </section>

      {planFeatures.length > 0 && (
        <section className="mt-10">
          <h2 className="section-title mb-4">Included in your account</h2>
          <ul className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2 lg:grid-cols-3">
            {planFeatures.map((f) => (
              <li className="flex items-center gap-2" key={f}>
                <Check aria-hidden className="h-4 w-4 shrink-0 text-primary" />
                <span className={f === highlighted ? "font-medium text-ai" : undefined}>
                  {FEATURE_META[f]?.label ?? f}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}

      {lockedFeatures.length > 0 && (
        <section className="mt-10">
          <h2 className="section-title mb-4">Locked on your plan</h2>
          <div className="grid-responsive">
            {lockedFeatures.map(([key, info]) => (
              <div className="card-base flex flex-col gap-2 p-5" key={key}>
                <div className="flex items-center gap-2">
                  <Lock aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
                  <p className="font-medium">{FEATURE_META[key]?.label ?? key}</p>
                </div>
                <p className="text-sm text-muted-foreground">{info.reason}</p>
              </div>
            ))}
          </div>
        </section>
      )}

      {myUsage.usage.length > 0 && (
        <section className="mt-10">
          <h2 className="section-title mb-4">Usage this month</h2>
          <div className="grid-responsive">
            {myUsage.usage.map((u) => {
              const pct = u.limit > 0 ? Math.min(100, Math.round((u.used / u.limit) * 100)) : 0;
              return (
                <div className="card-base flex flex-col gap-3 p-5" key={u.feature_key}>
                  <div className="flex-between text-sm">
                    <span className="font-medium">
                      {u.feature_key === "lab_hours" ? "Lab hours" : u.feature_key}
                    </span>
                    <span className="text-muted-foreground">
                      {u.used} / {u.limit} hrs
                    </span>
                  </div>
                  <div className="progress-track h-2">
                    {/* eslint-disable-next-line no-restricted-syntax -- dynamic progress width requires inline style */}
                    <div aria-hidden className="progress-fill h-full" style={{ width: `${pct}%` }} />
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      )}
    </div>
  );
}

interface PlanCardProps {
  tier: PricingTier;
  current: boolean;
  included: boolean;
  offers: PlanOffer[];
  subscribed: boolean;
}

function PlanCard({ tier, current, included, offers, subscribed }: PlanCardProps) {
  const sold = offers.length > 0;
  const onSale = sold || subscribed || !tier.cta_disabled;
  return (
    <article className="card-base flex flex-col gap-4 p-6">
      <div className="flex items-start justify-between gap-2">
        <h3 className="text-lg font-semibold">{tier.name}</h3>
        {current ? <Badge>Current</Badge> : !onSale && <Badge variant="outline">Not on sale yet</Badge>}
      </div>
      {sold ? (
        <PlanPrice offers={offers} />
      ) : (
        <p className="flex items-baseline gap-1.5">
          <span className="text-2xl font-bold">{tier.price}</span>
          {tier.billing_note && <span className="text-sm text-muted-foreground">{tier.billing_note}</span>}
        </p>
      )}
      <p className="text-sm text-muted-foreground">{tier.tagline}</p>

      {!current && !onSale && <p className="-mb-2 text-xs uppercase tracking-widest text-muted-foreground">Planned to include</p>}
      <ul className="flex flex-col gap-1.5 text-sm">
        {tier.features.map((feature) => (
          <li className="flex items-start gap-2" key={feature}>
            {current || onSale ? (
              <Check aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
            ) : (
              <Circle aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
            )}
            <span className={current || onSale ? undefined : "text-muted-foreground"}>{feature}</span>
          </li>
        ))}
      </ul>

      {current ? (
        <p className="mt-auto text-center text-sm font-medium text-muted-foreground">Your current plan</p>
      ) : included ? (
        <p className="mt-auto text-center text-sm font-medium text-muted-foreground">Included in your plan</p>
      ) : sold ? (
        <SubscribeButton account="me" offers={offers} />
      ) : subscribed ? (
        <p className="mt-auto text-center text-sm text-muted-foreground">See your subscription above to change plans.</p>
      ) : onSale && tier.cta_href ? (
        <Button asChild className="mt-auto w-full">
          <Link href={tier.cta_href}>{tier.cta_label}</Link>
        </Button>
      ) : (
        <p className="mt-auto text-center text-sm text-muted-foreground">Not on sale yet. Nothing is charged until it is.</p>
      )}
    </article>
  );
}
