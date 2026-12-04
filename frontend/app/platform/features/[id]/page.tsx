import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { apiGet, nullIfMissing } from "@/lib/server/api";
import { OrgFeatureFlagRow, type OrgFeatureFlagData } from "@/app/platform/features/[id]/org-feature-flag-row";
import { setOrgTierAction } from "@/app/platform/features/[id]/actions";
import { TierSelector } from "@/components/shared/tier-selector";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import ROUTES from "@/lib/routes";
import type { AdminOrgSummary } from "@/lib/orgs/types";
import type { FeatureGroupList } from "@/lib/feature-groups";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface PageProps {
  params: Promise<{ id: string }>;
}

async function fetchOrg(orgId: string): Promise<AdminOrgSummary | null> {
  const { items: orgs } = await apiGet<{ items: AdminOrgSummary[] }>(`/api/admin/orgs?search=${encodeURIComponent(orgId)}`);
  return orgs.find((o) => o.id === orgId) ?? null;
}

export const metadata: Metadata = {
  title: "Organisation Features — Platform Console",
};

export default async function PlatformOrgFeaturesPage({ params }: PageProps) {
  const { id: orgId } = await params;
  const [org, flagList, orgTiers, groups] = await Promise.all([
    fetchOrg(orgId),
    apiGet<{ flags: OrgFeatureFlagData[] }>(`/api/admin/orgs/${encodeURIComponent(orgId)}/feature-flags`).catch(nullIfMissing),
    getPublicPricingTiers("org"),
    apiGet<FeatureGroupList>("/api/admin/feature-groups"),
  ]);
  if (!org || !flagList) notFound();
  const { flags } = flagList;
  const inPreview = new Set(groups.items.flatMap((g) => g.features));

  return (
    <div className="page-container">
      <Breadcrumb items={[{ href: ROUTES.PLATFORM_FEATURES, label: "Features" }, { label: org.name }]} />

      <PageHeader
        description="Turning a feature off here hides it for every member of this organisation, regardless of any per-member grant an org admin has set."
        title={`Features — ${org.name}`}
      />

      <section className="mt-8 card-base flex flex-col gap-3 p-6 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="font-semibold">Plan tier</h2>
          <p className="text-sm text-muted-foreground">
            Gates assessments and GitLab integration for this org.
          </p>
        </div>
        <TierSelector currentTierId={org.tier_id} tiers={orgTiers} onSelect={setOrgTierAction.bind(null, orgId)} />
      </section>

      <section className="mt-6 card-base p-6">
        {flags.map((flag) => (
          <OrgFeatureFlagRow flag={flag} inPreview={inPreview.has(flag.key)} key={`${flag.key}:${flag.enabled}:${flag.default}`} orgId={orgId} />
        ))}
      </section>
    </div>
  );
}
