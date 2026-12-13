import type { Metadata } from "next";
import Link from "next/link";
import { Check, Lock, Sparkles } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyUsage } from "@/lib/server/entitlements";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { FEATURE_META, type Feature, type LockedFeatureInfo } from "@/lib/features";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = {
  title: "Billing & Plans",
  description: "Your plan, entitlements, and usage.",
};

interface BillingPageProps {
  searchParams: Promise<{ feature?: string }>;
}

export default async function BillingPage({ searchParams }: BillingPageProps) {
  const { feature } = await searchParams;
  const [{ entitlements, lockedInfo }, myUsage, tiers] = await Promise.all([
    getFeatureConfig(),
    getMyUsage(),
    getPublicPricingTiers("individual"),
  ]);
  const highlighted = feature && feature in FEATURE_META ? (feature as Feature) : undefined;
  const lockedFeatures = Object.entries(lockedInfo) as [Feature, LockedFeatureInfo][];

  return (
    <div>
      <PageHeader description="Your plan, entitlements, and usage." title="Billing & Plans" />

      {highlighted && (
        <IconMessage
          className="ai-surface mb-6 rounded-md px-4 py-3 text-ai"
          icon={Sparkles}
          tone="ai"
          variant="plain"
        >
          <span className="font-medium">{FEATURE_META[highlighted].label}</span> is included in your current plan — see below.
        </IconMessage>
      )}

      <section className="grid-responsive">
        {tiers.map((tier) => (
          <article className="card-base flex flex-col gap-4 p-6" key={tier.id}>
            <div className="flex items-start justify-between gap-2">
              <h3 className="text-lg font-semibold">{tier.name}</h3>
              {tier.id === myUsage.tier_id && <Badge>Current</Badge>}
            </div>
            <p className="flex items-baseline gap-1.5">
              <span className="text-2xl font-bold">{tier.price}</span>
              {tier.billing_note && <span className="text-sm text-muted-foreground">{tier.billing_note}</span>}
            </p>
            <p className="text-sm text-muted-foreground">{tier.tagline}</p>

            {tier.id === myUsage.tier_id && (
              <ul className="flex flex-col gap-1.5 text-sm">
                {entitlements.map((f) => (
                  <li className="flex items-center gap-2" key={f}>
                    <Check aria-hidden className="h-4 w-4 shrink-0 text-primary" />
                    <span className={f === highlighted ? "font-medium text-ai" : undefined}>
                      {FEATURE_META[f]?.label ?? f}
                    </span>
                  </li>
                ))}
              </ul>
            )}

            {tier.id === myUsage.tier_id ? (
              <p className="mt-auto text-center text-sm font-medium text-muted-foreground">Your current plan</p>
            ) : !tier.cta_disabled && tier.cta_href ? (
              <Button asChild className="mt-auto w-full">
                <Link href={tier.cta_href}>{tier.cta_label}</Link>
              </Button>
            ) : (
              <Button className="mt-auto w-full" disabled variant="outline">
                {tier.cta_label}
              </Button>
            )}
          </article>
        ))}
      </section>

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
