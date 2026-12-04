import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Gauge } from "lucide-react";

import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { getOrgUsage } from "@/lib/orgs/server";
import { usagePercent, USAGE_LABELS } from "@/lib/orgs/usage";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { formatBytes } from "@/lib/utils";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Usage — Organisation Settings",
};

export default async function OrgUsagePage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) notFound();

  const usage = await getOrgUsage();
  if (!usage) notFound();

  return (
    <div className="card-base p-6">
      <SectionHeader
        description={`What your organisation uses against the ${usage.tier_name} plan.`}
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
  );
}
