"use client";

import { humanizeKey } from "@/lib/humanize";
import { formatDate } from "@/lib/tickets/format";
import Link from "next/link";
import { useSearchParams } from "next/navigation";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { apiFetchLoader, useInfinitePage } from "@/lib/use-infinite-page";
import { ITEM_PRIORITY_VARIANT, ITEM_STATUS_LABEL, ITEM_STATUS_VARIANT, ITEM_TYPE_LABEL } from "@/lib/workspace/items-constants";
import type { Page, WorkItem } from "@/lib/workspace/types";
import ROUTES from "@/lib/routes";

interface ItemListProps {
  workspaceId: string;
  initialPage: Page<WorkItem>;
}

export function ItemList({ workspaceId, initialPage }: ItemListProps) {
  const searchParams = useSearchParams();
  const { items, hasMore, loading, fetchNext } = useInfinitePage(initialPage, apiFetchLoader((cursor) => {
    const params = new URLSearchParams(searchParams.toString());
    params.set("cursor", cursor);
    params.set("limit", "30");
    return `/workspaces/${workspaceId}/items?${params.toString()}`;
  }));

  if (items.length === 0) {
    return <div className="empty-state"><p className="text-sm text-muted-foreground">No items match these filters.</p></div>;
  }

  return (
    <div className="flex flex-col gap-4">
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
              <th className="px-3 py-2">Key</th>
              <th className="px-3 py-2">Type</th>
              <th className="px-3 py-2">Title</th>
              <th className="px-3 py-2">Status</th>
              <th className="px-3 py-2">Priority</th>
              <th className="px-3 py-2">Owner</th>
              <th className="px-3 py-2">Updated</th>
            </tr>
          </thead>
          <tbody>
            {items.map((item) => {
              const owner = item.assignees.find((a) => a.role === "owner");
              return (
                <tr className="whitespace-nowrap border-b border-border last:border-0" key={item.id}>
                  <td className="px-3 py-2 font-mono text-xs">{item.key}</td>
                  <td className="px-3 py-2">{ITEM_TYPE_LABEL[item.type]}</td>
                  <td className="min-w-0 px-3 py-2 whitespace-normal">
                    <Link className="truncate hover:text-primary hover:underline" href={ROUTES.workspaceItem(workspaceId, item.key)}>
                      {item.title}
                    </Link>
                  </td>
                  <td className="px-3 py-2"><Badge variant={ITEM_STATUS_VARIANT[item.status]}>{ITEM_STATUS_LABEL[item.status]}</Badge></td>
                  <td className="px-3 py-2"><Badge variant={ITEM_PRIORITY_VARIANT[item.priority]}>{humanizeKey(item.priority)}</Badge></td>
                  <td className="min-w-0 px-3 py-2 truncate">{owner?.name ?? "—"}</td>
                  <td className="px-3 py-2 text-muted-foreground">{formatDate(item.updated_at)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ResponsiveTable>

      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </div>
  );
}
