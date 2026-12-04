import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { ReasonActionButton } from "@/components/platform/reason-action-button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import {
  eventState,
  isRefundable,
  productLabel,
  purchaseStatusLabel,
  purchaseStatusVariant,
  type PlatformPurchaseDetail,
} from "@/lib/platform-payments";
import ROUTES from "@/lib/routes";
import { apiGet, nullIfMissing } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { formatDateTime } from "@/lib/tickets/format";
import { refundPurchaseAction } from "../../actions";
import { ReplayButton } from "../../replay-button";

export const metadata: Metadata = { title: "Purchase — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformPurchasePage({ params }: { params: Promise<{ id: string }> }) {
  await requirePlatformOwner();
  const { id } = await params;
  const p = await apiGet<PlatformPurchaseDetail>(`/api/admin/platform/payments/purchases/${id}`).catch(nullIfMissing);
  if (!p) notFound();

  const facts: [string, string][] = [
    ["Product", `${p.product_name || "—"} (${productLabel(p.product_type)})`],
    ["Organization", p.org_name],
    ["Buyer", p.user_email],
    ["Amount", formatMoney(p.amount_cents, p.currency)],
    ["Discount", formatMoney(p.discount_cents, p.currency)],
    ["Provider", p.provider],
    ["Order id", p.provider_ref],
    ["Payment id", p.payment_ref ?? "—"],
    ["Paid", formatDateTime(p.purchased_at)],
    ["Refunded", p.refunded_at ? formatDateTime(p.refunded_at) : "—"],
  ];

  return (
    <div className="page-container">
      <PageHeader
        badge={<Badge variant={purchaseStatusVariant(p.status)}>{purchaseStatusLabel(p.status)}</Badge>}
        description={<span className="break-all font-mono text-sm text-muted-foreground">{p.id}</span>}
        title="Purchase"
      >
        <Link className="text-sm text-muted-foreground hover:underline" href={ROUTES.PLATFORM_PAYMENTS}>
          Back to payments
        </Link>
      </PageHeader>

      <section className="card-base mt-6 p-5">
        <dl className="grid gap-x-8 gap-y-3 text-sm sm:grid-cols-2">
          {facts.map(([k, v]) => (
            <div className="min-w-0" key={k}>
              <dt className="text-muted-foreground">{k}</dt>
              <dd className="break-all">{v}</dd>
            </div>
          ))}
        </dl>
        {isRefundable(p.status) && (
          <div className="mt-5">
            <ReasonActionButton
              action={refundPurchaseAction.bind(null, p.id)}
              askReason
              description={`This refunds ${formatMoney(p.amount_cents, p.currency)} to the buyer through ${p.provider} and removes what the purchase granted. It cannot be undone.`}
              destructive
              label="Refund"
              successMessage="Purchase refunded."
              title="Refund this purchase?"
            />
          </div>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Webhook history</h2>
        {p.events.length === 0 ? (
          <div className="empty-state mt-3">
            <p className="text-muted-foreground">The gateway has sent no events for this purchase.</p>
          </div>
        ) : (
          <div className="mt-3">
            <ResponsiveTable>
              <table className="w-full text-sm">
                <thead>
                  <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                    <th className="pb-2 pr-6 font-medium">Event</th>
                    <th className="pb-2 pr-6 font-medium">Received</th>
                    <th className="pb-2 pr-6 text-right font-medium">Deliveries</th>
                    <th className="pb-2 pr-6 font-medium">State</th>
                    <th className="pb-2 font-medium"><span className="sr-only">Actions</span></th>
                  </tr>
                </thead>
                <tbody>
                  {p.events.map((e) => {
                    const state = eventState(e);
                    return (
                      <tr className="border-b border-border align-top last:border-0" key={e.id}>
                        <td className="min-w-0 py-3 pr-6">
                          <span className="font-medium">{e.event_type}</span>
                          {e.error && <p className="mt-1 text-xs text-destructive">{e.error}</p>}
                        </td>
                        <td className="whitespace-nowrap py-3 pr-6 text-muted-foreground">{formatDateTime(e.received_at)}</td>
                        <td className="py-3 pr-6 text-right tabular-nums">{e.delivery_count}</td>
                        <td className="py-3 pr-6"><Badge variant={state.variant}>{state.label}</Badge></td>
                        <td className="py-3">{e.replayable && <ReplayButton eventId={e.id} purchaseId={p.id} />}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </ResponsiveTable>
          </div>
        )}
      </section>
    </div>
  );
}
