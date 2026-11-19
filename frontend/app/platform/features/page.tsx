import type { Metadata } from "next";
import { apiGet } from "@/lib/server/api";
import { OrgFeatureTable } from "@/app/platform/features/org-feature-table";
import type { Page } from "@/lib/pagination";
import type { AdminOrgSummary } from "@/lib/orgs/types";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = {
  title: "Features — Platform Console",
};

export default async function PlatformFeaturesPage({
  searchParams,
}: {
  searchParams: Promise<{ search?: string }>;
}) {
  const { search } = await searchParams;
  const searchTerm = search?.trim() ?? "";
  const qs = searchTerm ? `?${new URLSearchParams({ search: searchTerm })}` : "";
  const page = await apiGet<Page<AdminOrgSummary>>(`/api/admin/orgs${qs}`);
  const orgs = page.items;

  return (
    <div className="page-container">
      <PageHeader title="Features" description="Pick an organisation to turn its features on or off." />

      <section className="mt-6">
        {orgs.length === 0 ? (
          <div className="empty-state">
            <p className="text-muted-foreground">No organisations found.</p>
          </div>
        ) : (
          <OrgFeatureTable page={page} search={searchTerm} />
        )}
      </section>
    </div>
  );
}
