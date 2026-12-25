"use client";

import Link from "next/link";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreInvoicesAction } from "@/lib/billing/actions";
import type { Invoice } from "@/lib/billing/types";
import ROUTES from "@/lib/routes";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";

export function InvoiceList({ page }: { page: Page<Invoice> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreInvoicesAction);
  if (items.length === 0) return <p className="text-sm text-muted-foreground">You have no invoices yet.</p>;
  return (
    <>
      <ul className="flex flex-col gap-3">
        {items.map((i) => (
          <li className="card-base flex-between gap-4 p-4" key={i.id}>
            <div>
              <Link className="font-medium hover:underline" href={ROUTES.invoice(i.id)}>{i.number}</Link>
              <p className="text-sm text-muted-foreground">{i.details.item} · {formatDateTime(i.issued_at)}</p>
            </div>
            <span className="tabular-nums">{i.kind === "credit_note" && "−"}{formatMoney(i.total_cents, i.currency)}</span>
          </li>
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
