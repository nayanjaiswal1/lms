"use client";

import Link from "next/link";

import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { Badge } from "@/components/ui/badge";
import { ResponsiveTable } from "@/components/ui/responsive-table";
import type { Page } from "@/lib/pagination";
import { orgStatusLabel, orgStatusVariant, type PlatformOrgSummary } from "@/lib/platform-orgs";
import ROUTES from "@/lib/routes";
import { formatDate } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMorePlatformOrgsAction } from "./actions";

interface OrgsTableProps {
  page: Page<PlatformOrgSummary>;
  /** The filter query string, so later pages match the first. */
  query: string;
}

export function OrgsTable({ page, query }: OrgsTableProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMorePlatformOrgsAction(query, cursor),
  );

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
              <th className="pb-2 pr-6 font-medium">Organization</th>
              <th className="pb-2 pr-6 font-medium">Plan</th>
              <th className="pb-2 pr-6 text-right font-medium">Members</th>
              <th className="pb-2 pr-6 font-medium">Created</th>
              <th className="pb-2 font-medium">Status</th>
            </tr>
          </thead>
          <tbody>
            {items.map((org) => (
              <tr className="whitespace-nowrap border-b border-border last:border-0 hover:bg-muted/50" key={org.id}>
                <td className="min-w-0 py-3 pr-6">
                  <Link className="font-medium hover:underline" href={ROUTES.platformOrg(org.id)}>
                    {org.name}
                  </Link>
                  <span className="ml-2 break-all font-mono text-xs text-muted-foreground">{org.slug}</span>
                </td>
                <td className="py-3 pr-6">{org.tier_name}</td>
                <td className="py-3 pr-6 text-right tabular-nums">{org.member_count}</td>
                <td className="py-3 pr-6 text-muted-foreground">{formatDate(org.created_at)}</td>
                <td className="py-3">
                  <Badge variant={orgStatusVariant(org.status)}>{orgStatusLabel(org.status)}</Badge>
                  {org.delete_after && (
                    <span className="ml-2 text-xs text-muted-foreground">until {formatDate(org.delete_after)}</span>
                  )}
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
