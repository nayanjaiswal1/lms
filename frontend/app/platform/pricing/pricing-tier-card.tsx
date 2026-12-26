import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import type { PlanLimit } from "@/lib/server/entitlements";
import type { PricingTier } from "@/lib/server/pricing";
import { EditPlanLimitsDialog } from "./edit-plan-limits-dialog";
import { EditPricingTierDialog } from "./edit-pricing-tier-dialog";

interface PricingTierCardProps {
  tier: PricingTier;
  limits: PlanLimit[];
}

export function PricingTierCard({ tier, limits }: PricingTierCardProps) {
  return (
    <article className="card-base flex flex-col gap-3">
      <div className="flex items-start justify-between gap-2">
        <div>
          <h3 className="subsection-title">{tier.name}</h3>
          <p className="text-sm text-muted-foreground">{tier.tagline}</p>
        </div>
        {tier.highlighted && !tier.cta_disabled && <Badge>Most popular</Badge>}
        {tier.highlighted && tier.cta_disabled && <Badge variant="outline">Highlight hidden: not on sale</Badge>}
      </div>

      <div className="flex items-baseline gap-1.5">
        <span className="text-xl font-bold">{tier.price}</span>
        <span className="text-sm text-muted-foreground">{tier.billing_note}</span>
      </div>

      <ul className="flex list-disc flex-col gap-1 ps-4 text-sm text-muted-foreground">
        {tier.features.map((feature) => (
          <li key={feature}>{feature}</li>
        ))}
      </ul>

      <div className="mt-auto flex-between gap-2 border-t border-border pt-3">
        <span className="text-xs text-muted-foreground">
          {tier.cta_disabled ? "Not on sale" : `Button opens ${tier.cta_href}`}
        </span>
        <div className="flex gap-2">
          <EditPlanLimitsDialog limits={limits} tierId={tier.id} tierName={tier.name} />
          <EditPricingTierDialog tier={tier} />
        </div>
      </div>
    </article>
  );
}
