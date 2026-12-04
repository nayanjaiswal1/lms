import Link from "next/link";
import { AlertTriangle } from "lucide-react";

import { buttonVariants } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";
import { nearLimit, usagePercent, USAGE_LABELS, type OrgUsage } from "@/lib/orgs/usage";

interface UsageBannerProps {
  usage: OrgUsage | null;
}

/** Warns org admins when a plan limit is at 80% or more, with a way to upgrade. */
export function UsageBanner({ usage }: UsageBannerProps) {
  const near = usage ? nearLimit(usage.usage) : [];
  if (!usage || near.length === 0) return null;
  const worst = near[0];
  const full = usagePercent(worst) >= 100;
  const label = USAGE_LABELS[worst.key] ?? worst.key;
  return (
    <output className="card-base mb-6 flex flex-wrap items-center gap-4 border-warning/40 p-4">
      <AlertTriangle aria-hidden className="h-5 w-5 shrink-0 text-warning" />
      <p className="min-w-0 flex-1 text-sm text-foreground">
        {full
          ? `${label} is full on the ${usage.tier_name} plan. New uploads are blocked until you free space or upgrade.`
          : `${label} is ${usagePercent(worst)}% used on the ${usage.tier_name} plan.`}
      </p>
      <Link className={buttonVariants({ size: "sm" })} href={ROUTES.CONTACT}>
        Upgrade plan
      </Link>
    </output>
  );
}
