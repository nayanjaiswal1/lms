"use client";

import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { ResponsiveTable } from "@/components/ui/responsive-table";
import type { Page } from "@/lib/pagination";
import type { Ticket } from "@/lib/server/tickets";
import { loadMoreSupportQueueAction } from "@/lib/tickets/actions";
import { TICKET_STATUS_VARIANT, TICKET_PRIORITY_VARIANT, categoryLabel, formatDate } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";

interface SupportQueueTableProps {
  page: Page<Ticket>;
  /** Active status filter, so further pages stay filtered. */
  status?: string;
  /** Queue URL (with its filter) that a row's ?ticket= link is appended to. */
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
            <tr className="whitespace-nowrap border-b border-border text-left text-xs text-muted-foreground">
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
                <td className="max-w-xs truncate whitespace-normal py-2.5 pr-4">
                  <Link className="font-medium text-foreground hover:text-primary" href={rowHref(t.id)}>
                    {t.subject}
                  </Link>
                </td>
                <td className="py-2.5 pr-4 text-muted-foreground">{categoryLabel(t.category ?? "other")}</td>
                <td className="py-2.5 pr-4">
                  <Badge variant={TICKET_PRIORITY_VARIANT[t.priority ?? "normal"]}>{t.priority}</Badge>
                </td>
                <td className="py-2.5 pr-4">
                  <Badge variant={TICKET_STATUS_VARIANT[t.status]}>{t.status.replace("_", " ")}</Badge>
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
