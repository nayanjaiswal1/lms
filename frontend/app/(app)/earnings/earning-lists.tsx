"use client";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreEntriesAction, loadMoreMyPayoutsAction } from "@/lib/billing/actions";
import { PAYOUT_LABELS, percent, SOURCE_LABELS, type EarningEntry, type Payout } from "@/lib/billing/types";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";

export function PayoutList({ page }: { page: Page<Payout> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreMyPayoutsAction);
  if (items.length === 0) return null;
  return (
    <section className="flex flex-col gap-3">
      <h3 className="subsection-title">Payouts</h3>
      <ul className="flex flex-col gap-3">
        {items.map((p) => (
          <li className="card-base flex-between gap-4 p-4" key={p.id}>
            <div>
              <p className="font-medium tabular-nums">{formatMoney(p.amount_cents, p.currency)}</p>
              <p className="text-sm text-muted-foreground">{SOURCE_LABELS[p.source]} · {formatDateTime(p.created_at)}</p>
              {p.note && <p className="text-sm">{p.note}</p>}
            </div>
            <Badge variant={p.status === "failed" ? "destructive" : "secondary"}>{PAYOUT_LABELS[p.status]}</Badge>
          </li>
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </section>
  );
}

export function EntryList({ page }: { page: Page<EarningEntry> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreEntriesAction);
  return (
    <section className="flex flex-col gap-3">
      <h3 className="subsection-title">All entries</h3>
      {items.length === 0 && <p className="text-sm text-muted-foreground">Nothing here yet.</p>}
      <ul className="flex flex-col divide-y divide-border">
        {items.map((e) => (
          <li className="flex-between gap-4 py-3 text-sm" key={e.id}>
            <div>
              <p className="font-medium">{e.kind === "refund" ? "Refund: " : ""}{e.course_title ?? "Removed course"}</p>
              <p className="text-muted-foreground">
                {SOURCE_LABELS[e.source]} · {formatDateTime(e.created_at)}
                {e.share_bp > 0 && ` · ${percent(e.share_bp)} of ${formatMoney(e.base_cents, e.currency)}`}
              </p>
            </div>
            <span className="tabular-nums">{formatMoney(e.amount_cents, e.currency)}</span>
          </li>
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </section>
  );
}
