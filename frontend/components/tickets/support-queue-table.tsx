"use client";

import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { Ticket } from "@/lib/server/tickets";
import { loadMoreSupportQueueAction } from "@/lib/tickets/actions";
import { TICKET_PRIORITY_VARIANT, categoryLabel, formatDate } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { StatusBadge } from "@/components/shared/status-badge";
import { humanizeKey } from "@/lib/humanize";

interface SupportQueueTableProps {
  page: Page<Ticket>;
  status?: string;
  basePath: string;
}

export function SupportQueueTable({ page, status, basePath }: SupportQueueTableProps) {
  const { items: tickets, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMoreSupportQueueAction(cursor, status),
  );

  function rowHref(id: string): string {
    return `${basePath}${basePath.includes("?") ? "&" : "?"}ticket=${id}`;
  }

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Subject</th>
              <th className="pb-2 font-medium">Category</th>
              <th className="pb-2 font-medium">Priority</th>
              <th className="pb-2 font-medium">Status</th>
              <th className="pb-2 font-medium">Opened</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {tickets.map((t) => (
              <tr className="whitespace-nowrap" key={t.id}>
                <td className="max-w-xs truncate whitespace-normal py-2.5 pe-4">
                  <Link className="font-medium text-foreground hover:text-primary" href={rowHref(t.id)}>
                    {t.subject}
                  </Link>
                </td>
                <td className="py-2.5 pe-4 text-muted-foreground">{categoryLabel(t.category ?? "other")}</td>
                <td className="py-2.5 pe-4">
                  <Badge variant={TICKET_PRIORITY_VARIANT[t.priority ?? "normal"]}>{humanizeKey(t.priority ?? "normal")}</Badge>
                </td>
                <td className="py-2.5 pe-4">
                  <StatusBadge status={t.status} />
                </td>
                <td className="py-2.5 text-muted-foreground">{formatDate(t.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
