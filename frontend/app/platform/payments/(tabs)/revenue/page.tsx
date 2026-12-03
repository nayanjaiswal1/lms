import type { Metadata } from "next";

import { ResponsiveTable } from "@/components/ui/responsive-table";
import { formatMoney } from "@/lib/money";
import { REVENUE_GRANULARITY_OPTIONS, REVENUE_RANGE_OPTIONS, type RevenueReport } from "@/lib/platform-payments";
import { apiGet } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { formatDate } from "@/lib/tickets/format";
import { RevenueFilters } from "../../revenue-filters";

export const metadata: Metadata = { title: "Revenue — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformRevenuePage({ searchParams }: { searchParams: Promise<{ by?: string; days?: string }> }) {
  await requirePlatformOwner();
  const sp = await searchParams;
  const by = REVENUE_GRANULARITY_OPTIONS.find((o) => o.value === sp.by)?.value ?? "day";
  const days = REVENUE_RANGE_OPTIONS.find((o) => o.value === sp.days)?.value ?? "30";
  const report = await apiGet<RevenueReport>(`/api/admin/platform/payments/revenue?by=${by}&days=${days}`);

  // Totals per currency: amounts in different currencies are never added together.
  const totals = new Map<string, { gross: number; refunds: number; net: number }>();
  for (const p of report.items) {
    const t = totals.get(p.currency) ?? { gross: 0, refunds: 0, net: 0 };
    t.gross += p.gross_cents;
    t.refunds += p.refund_cents;
    t.net += p.net_cents;
    totals.set(p.currency, t);
  }

  return (
    <>
      <RevenueFilters />
      <p className="mt-3 text-sm text-muted-foreground">
        Sales count on the {by} they were paid, refunds on the {by} they were refunded (UTC). Net is gross minus refunds.
      </p>
      {report.items.length === 0 ? (
        <div className="empty-state mt-6">
          <p className="text-muted-foreground">No sales or refunds in this range.</p>
        </div>
      ) : (
        <>
          <div className="grid-stats mt-6">
            {[...totals].map(([currency, t]) => (
              <div className="card-base p-4" key={currency}>
                <p className="text-xs text-muted-foreground">Net · {currency}</p>
                <p className="mt-1 text-xl font-semibold tabular-nums">{formatMoney(t.net, currency)}</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {formatMoney(t.gross, currency)} gross − {formatMoney(t.refunds, currency)} refunds
                </p>
              </div>
            ))}
          </div>
          <section className="mt-6">
            <ResponsiveTable>
              <table className="w-full text-sm">
                <thead>
                  <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                    <th className="pb-2 pr-6 font-medium">{by === "week" ? "Week of" : "Day"}</th>
                    <th className="pb-2 pr-6 text-right font-medium">Sales</th>
                    <th className="pb-2 pr-6 text-right font-medium">Gross</th>
                    <th className="pb-2 pr-6 text-right font-medium">Refunds</th>
                    <th className="pb-2 text-right font-medium">Net</th>
                  </tr>
                </thead>
                <tbody>
                  {report.items.map((p) => (
                    <tr className="whitespace-nowrap border-b border-border last:border-0" key={`${p.bucket}-${p.currency}`}>
                      <td className="py-3 pr-6">{formatDate(p.bucket)}</td>
                      <td className="py-3 pr-6 text-right tabular-nums">{p.sales}</td>
                      <td className="py-3 pr-6 text-right tabular-nums">{formatMoney(p.gross_cents, p.currency)}</td>
                      <td className="py-3 pr-6 text-right tabular-nums">
                        {formatMoney(p.refund_cents, p.currency)}
                        {p.refunds > 0 && <span className="ml-1 text-xs text-muted-foreground">({p.refunds})</span>}
                      </td>
                      <td className="py-3 text-right font-medium tabular-nums">{formatMoney(p.net_cents, p.currency)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </ResponsiveTable>
          </section>
        </>
      )}
    </>
  );
}
