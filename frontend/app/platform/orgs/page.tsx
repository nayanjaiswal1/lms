import type { Metadata } from "next";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { ORG_SEARCH_MAX, type PlatformOrgSummary } from "@/lib/platform-orgs";
import { apiGet } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { OrgFilters } from "./org-filters";
import { OrgsTable } from "./orgs-table";

export const metadata: Metadata = { title: "Organizations — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformOrgsPage({
  searchParams,
}: {
  searchParams: Promise<{ search?: string; status?: string; tier?: string }>;
}) {
  await requirePlatformOwner();
  const sp = await searchParams;
  const params = new URLSearchParams();
  const search = sp.search?.trim().slice(0, ORG_SEARCH_MAX);
  if (search) params.set("search", search);
  if (sp.status) params.set("status", sp.status);
  if (sp.tier) params.set("tier", sp.tier);
  const query = params.toString();

  const [page, tiers] = await Promise.all([
    apiGet<Page<PlatformOrgSummary>>(`/api/admin/platform/orgs${query ? `?${query}` : ""}`),
    getPublicPricingTiers("org"),
  ]);

  return (
    <div className="page-container">
      <PageHeader
        description="Every organization on the platform. Open one to suspend it, change its owner or delete it."
        title="Organizations"
      />
      <div className="mt-6">
        <OrgFilters tiers={tiers.map((t) => ({ value: t.id, label: t.name }))} />
      </div>
      <section className="mt-6">
        {page.items.length === 0 ? (
          <div className="empty-state">
            <p className="text-muted-foreground">No organizations match.</p>
          </div>
        ) : (
          <OrgsTable page={page} query={query} />
        )}
      </section>
    </div>
  );
}
