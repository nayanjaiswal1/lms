import type { Metadata } from "next";

import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { EVENT_FILTER_OPTIONS, type PlatformPaymentEvent } from "@/lib/platform-payments";
import { apiGet } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { EventFilter } from "../../event-filter";
import { EventsTable } from "../../events-table";

export const metadata: Metadata = { title: "Payment webhooks — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformWebhooksPage({ searchParams }: { searchParams: Promise<{ filter?: string }> }) {
  await requirePlatformOwner();
  const { filter } = await searchParams;
  const selected = EVENT_FILTER_OPTIONS.find((o) => o.value === filter)?.value ?? "failed";
  const query = new URLSearchParams({ filter: selected }).toString();
  const page = await apiGet<Page<PlatformPaymentEvent>>(`/api/admin/platform/payments/events?${query}`);

  return (
    <>
      <EventFilter />
      <p className="mt-3 text-sm text-muted-foreground">
        Replay re-runs a stored event. It cannot grant or refund twice: an already-applied purchase is left alone.
      </p>
      <section className="mt-6">
        {page.items.length === 0 ? (
          <div className="empty-state">
            <p className="text-muted-foreground">No events in this view.</p>
          </div>
        ) : (
          <EventsTable page={page} query={query} />
        )}
      </section>
    </>
  );
}
