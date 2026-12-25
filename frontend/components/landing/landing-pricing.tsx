import Link from "next/link";
import { Suspense, type ReactNode } from "react";
import { Check, Circle } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Reveal } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";
import { PlanIntervalToggle } from "@/components/subscriptions/plan-interval-toggle";
import { PlanLink } from "@/components/subscriptions/plan-link";
import { PlanPrice } from "@/components/subscriptions/plan-price";
import type { PricingTier } from "@/lib/server/pricing";
import { bestYearlySaving, hasBothIntervals, offersOf } from "@/lib/subscriptions/plans";
import type { PlanOffer } from "@/lib/subscriptions/types";

interface LandingPricingProps {
  title: string;
  subtitle: string;
  tiers: PricingTier[];
  note?: ReactNode;
  contactHref?: string;
  offers: PlanOffer[];
  planHref: string;
}

export function LandingPricing({ title, subtitle, tiers, note, contactHref, offers, planHref }: LandingPricingProps) {
  return (
    <section
      aria-labelledby="pricing-heading"
      className="scroll-mt-16 py-10 sm:py-12"
      id="pricing"
    >
      <div className="page-container">
        <Reveal>
          <h2 className="text-balance text-center text-2xl font-extrabold tracking-tight sm:text-3xl" id="pricing-heading">
            {title}
          </h2>
          <p className="mx-auto mt-3 max-w-xl text-pretty text-center text-base text-muted-foreground">
            {subtitle}
          </p>
        </Reveal>

        {hasBothIntervals(offers) && (
          <div className="mt-6">
            <Suspense>
              <PlanIntervalToggle saving={bestYearlySaving(offers)} />
            </Suspense>
          </div>
        )}

        <div className="mt-8 grid-responsive">
          {tiers.map((tier, index) => (
            <Reveal delay={index * 0.08} key={tier.id}>
              <PricingCard contactHref={contactHref} offers={offersOf(offers, tier.id)} planHref={planHref} tier={tier} />
            </Reveal>
          ))}
        </div>

        {note && (
          <Reveal className="mt-8 text-center text-sm text-muted-foreground" delay={0.1}>
            {note}
          </Reveal>
        )}
      </div>
    </section>
  );
}

interface PricingCardProps {
  tier: PricingTier;
  contactHref?: string;
  offers: PlanOffer[];
  planHref: string;
}

function PricingCard({ tier, contactHref, offers, planHref }: PricingCardProps) {
  const sold = offers.length > 0;
  const onSale = sold || !tier.cta_disabled;
  const FeatureIcon = onSale ? Check : Circle;
  return (
    <article className={cn("card-base flex h-full flex-col gap-3 p-5", onSale && "border-primary shadow-raised")}>
      <div className="flex items-start justify-between gap-2">
        <h3 className="text-lg font-semibold">{tier.name}</h3>
        {onSale && tier.highlighted && <Badge>Most popular</Badge>}
        {!onSale && <Badge variant="outline">Not on sale yet</Badge>}
      </div>
      {sold ? (
        <Suspense>
          <PlanPrice offers={offers} />
        </Suspense>
      ) : (
        <div className="flex items-baseline gap-1.5">
          <span className={cn("text-xl font-semibold", !onSale && "text-muted-foreground")}>{tier.price}</span>
          <span className="text-sm text-muted-foreground">{tier.billing_note}</span>
        </div>
      )}
      <p className="text-sm text-muted-foreground">{tier.tagline}</p>

      {!onSale && <p className="-mb-1 text-xs uppercase tracking-widest text-muted-foreground">Planned to include</p>}
      <ul className="flex flex-1 flex-col gap-2.5 text-sm">
        {tier.features.map((feature) => (
          <li className="flex items-start gap-2" key={feature}>
            <FeatureIcon aria-hidden className={cn("mt-0.5 h-4 w-4 shrink-0", onSale ? "text-primary" : "text-muted-foreground")} />
            <span className={onSale ? "text-foreground" : "text-muted-foreground"}>{feature}</span>
          </li>
        ))}
      </ul>

      {sold ? (
        <Suspense>
          <PlanLink href={planHref} name={tier.name} />
        </Suspense>
      ) : (
        <PricingCta contactHref={contactHref} tier={tier} />
      )}
    </article>
  );
}

function PricingCta({ tier, contactHref }: { tier: PricingTier; contactHref?: string }) {
  if (!tier.cta_disabled && tier.cta_href) {
    return (
      <Button asChild className="mt-auto w-full">
        <Link href={tier.cta_href}>{tier.cta_label}</Link>
      </Button>
    );
  }
  if (contactHref) {
    return (
      <Button asChild className="mt-auto w-full" variant="outline">
        <a href={contactHref}>Contact us about {tier.name}</a>
      </Button>
    );
  }
  return (
    <Button className="mt-auto w-full" disabled variant="outline">
      {tier.cta_label}
    </Button>
  );
}
