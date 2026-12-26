"use client";

import { StatusBadge } from "@/components/shared/status-badge";
import Link from "next/link";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { loadMoreFeatureOrgsAction } from "@/app/platform/features/actions";
import ROUTES from "@/lib/routes";
import type { AdminOrgSummary } from "@/lib/orgs/types";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";

interface OrgFeatureTableProps {
  page: Page<AdminOrgSummary>;
  search: string;
}

export function OrgFeatureTable({ page, search }: OrgFeatureTableProps) {
  const { items: orgs, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMoreFeatureOrgsAction(search, cursor),
  );

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
              <th className="pb-2 pe-6 font-medium">Organization</th>
              <th className="pb-2 pe-4 font-medium">Slug</th>
              <th className="pb-2 font-medium">Status</th>
            </tr>
          </thead>
          <tbody>
            {orgs.map((org) => (
              <tr className="border-b border-border last:border-0 hover:bg-muted/50 whitespace-nowrap" key={org.id}>
                <td className="py-3 pe-6">
                  <Link className="font-medium hover:underline" href={ROUTES.platformOrgFeatures(org.id)}>
                    {org.name}
                  </Link>
                </td>
                <td className="py-3 pe-4 font-mono text-xs text-muted-foreground">{org.slug}</td>
                <td className="py-3">
                  <StatusBadge status={org.status} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
