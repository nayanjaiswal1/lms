import type { Metadata } from "next";
import Link from "next/link";
import ROUTES from "@/lib/routes";
import { apiGet } from "@/lib/server/api";
import { OrgFeatureTable } from "@/app/platform/features/org-feature-table";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { AdminOrgSummary } from "@/lib/orgs/types";
import { OrgSearch } from "./org-search";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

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
      <PageHeader
        title="Features"
        description={
          <p className="page-description">
            Pick an organisation to turn its features on or off. A feature in a{" "}
            <Link href={ROUTES.PLATFORM_FEATURE_GROUPS}>feature group</Link> stays limited to that group&apos;s members.
          </p>
        }
      />

      <OrgSearch />

      <section className="mt-6">
        {orgs.length === 0 ? (
          <div className="empty-state">
            <p className="text-muted-foreground">{searchTerm ? "No organisations match that search." : "No organisations found."}</p>
          </div>
        ) : (
          <OrgFeatureTable key={searchTerm} page={page} search={searchTerm} />
        )}
      </section>
    </div>
  );
}
