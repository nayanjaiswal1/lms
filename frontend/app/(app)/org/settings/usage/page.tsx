import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Gauge } from "lucide-react";

import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { getOrgUsage } from "@/lib/orgs/server";
import { usagePercent, USAGE_LABELS } from "@/lib/orgs/usage";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { CheckoutNotice } from "@/components/subscriptions/checkout-notice";
import { OrgPlans } from "@/components/subscriptions/org-plans";
import { SubscriptionPanel } from "@/components/subscriptions/subscription-panel";
import { getSubscription } from "@/lib/server/subscriptions";
import { CHECKOUT_DONE } from "@/lib/subscriptions/plans";
import { formatBytes } from "@/lib/utils";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Usage · Organization settings",
};

export default async function OrgUsagePage({ searchParams }: { searchParams: Promise<{ checkout?: string }> }) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) permissionDenied();

  const [usage, { subscription, offers }, { checkout }] = await Promise.all([getOrgUsage(), getSubscription("org"), searchParams]);
  if (!usage) notFound();

  return (
    <div className="space-y-6">
      <div className="card-base">
        <SectionHeader
          description={`What your organization uses against the ${usage.tier_name} plan.`}
          icon={Gauge}
          title="Usage"
        />
        <div className="mt-6 flex flex-col gap-5">
          {usage.usage.map((s) => {
            const pct = usagePercent(s);
            return (
              <div className="flex flex-col gap-2" key={s.key}>
                <div className="flex-between gap-4 text-sm">
                  <span className="font-medium text-foreground">{USAGE_LABELS[s.key] ?? s.key}</span>
                  <span className="text-muted-foreground">
                    {formatBytes(s.used)} / {s.limit === null ? "Unlimited" : formatBytes(s.limit)}
                  </span>
                </div>
                {s.limit !== null && (
                  <div aria-hidden className="progress-track">
                    <div className="progress-fill" style={{ ["--progress" as string]: `${pct}%` }} />
                  </div>
                )}
              </div>
            );
          })}
        </div>
      </div>
      {subscription && <SubscriptionPanel account="org" subscription={subscription} />}
      {!subscription && checkout === CHECKOUT_DONE && <CheckoutNotice />}
      {offers.length > 0 && <OrgPlans offers={offers} />}
    </div>
  );
}
