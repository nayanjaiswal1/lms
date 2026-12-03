"use client";

import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { Badge } from "@/components/ui/badge";
import { ResponsiveTable } from "@/components/ui/responsive-table";
import type { Page } from "@/lib/pagination";
import { eventState, type PlatformPaymentEvent } from "@/lib/platform-payments";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMorePlatformEventsAction } from "./actions";
import { ReplayButton } from "./replay-button";

interface EventsTableProps {
  page: Page<PlatformPaymentEvent>;
  /** The filter query string, so later pages match the first. */
  query: string;
}

export function EventsTable({ page, query }: EventsTableProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMorePlatformEventsAction(query, cursor),
  );

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
              <th className="pb-2 pr-6 font-medium">Event</th>
              <th className="pb-2 pr-6 font-medium">Provider</th>
              <th className="pb-2 pr-6 font-medium">Received</th>
              <th className="pb-2 pr-6 text-right font-medium">Deliveries</th>
              <th className="pb-2 pr-6 font-medium">State</th>
              <th className="pb-2 font-medium"><span className="sr-only">Actions</span></th>
            </tr>
          </thead>
          <tbody>
            {items.map((e) => {
              const state = eventState(e);
              return (
                <tr className="border-b border-border align-top last:border-0 hover:bg-muted/50" key={e.id}>
                  <td className="min-w-0 py-3 pr-6">
                    <span className="font-medium">{e.event_type}</span>
                    <span className="ml-2 break-all font-mono text-xs text-muted-foreground">{e.event_id}</span>
                    {e.error && <p className="mt-1 text-xs text-destructive">{e.error}</p>}
                  </td>
                  <td className="whitespace-nowrap py-3 pr-6 capitalize">{e.provider}</td>
                  <td className="whitespace-nowrap py-3 pr-6 text-muted-foreground">{formatDateTime(e.received_at)}</td>
                  <td className="py-3 pr-6 text-right tabular-nums">{e.delivery_count}</td>
                  <td className="py-3 pr-6"><Badge variant={state.variant}>{state.label}</Badge></td>
                  <td className="py-3">{e.replayable && <ReplayButton eventId={e.id} />}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ResponsiveTable>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
