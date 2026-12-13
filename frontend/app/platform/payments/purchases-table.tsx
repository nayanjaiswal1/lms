"use client";

import Link from "next/link";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { productLabel, purchaseStatusLabel, purchaseStatusVariant, type PlatformPurchase } from "@/lib/platform-payments";
import ROUTES from "@/lib/routes";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMorePlatformPurchasesAction } from "./actions";
import { EmailText } from "@/components/shared/email-text";

interface PurchasesTableProps {
  page: Page<PlatformPurchase>;
  query: string;
}

export function PurchasesTable({ page, query }: PurchasesTableProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMorePlatformPurchasesAction(query, cursor),
  );

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
              <th className="pb-2 pr-6 font-medium">Purchase</th>
              <th className="pb-2 pr-6 font-medium">Buyer</th>
              <th className="pb-2 pr-6 font-medium">Provider</th>
              <th className="pb-2 pr-6 text-right font-medium">Amount</th>
              <th className="pb-2 pr-6 font-medium">Date</th>
              <th className="pb-2 font-medium">Status</th>
            </tr>
          </thead>
          <tbody>
            {items.map((p) => (
              <tr className="whitespace-nowrap border-b border-border last:border-0 hover:bg-muted/50" key={p.id}>
                <td className="min-w-0 py-3 pr-6">
                  <Link className="font-medium hover:underline" href={ROUTES.platformPurchase(p.id)}>
                    {p.product_name || productLabel(p.product_type)}
                  </Link>
                  <span className="ml-2 text-xs text-muted-foreground">{productLabel(p.product_type)} · {p.org_name}</span>
                </td>
                <td className="py-3 pr-6"><EmailText email={p.user_email} /></td>
                <td className="py-3 pr-6 capitalize">{p.provider}</td>
                <td className="py-3 pr-6 text-right tabular-nums">{formatMoney(p.amount_cents, p.currency)}</td>
                <td className="py-3 pr-6 text-muted-foreground">{formatDateTime(p.purchased_at)}</td>
                <td className="py-3">
                  <Badge variant={purchaseStatusVariant(p.status)}>{purchaseStatusLabel(p.status)}</Badge>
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
