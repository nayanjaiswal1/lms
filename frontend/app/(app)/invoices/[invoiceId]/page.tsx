import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { getInvoice } from "@/lib/billing/server";
import { percent } from "@/lib/billing/types";
import { nullIfMissing } from "@/lib/server/api";
import { PrintButton } from "./print-button";

export const metadata: Metadata = { title: "Invoice" };

function Party({ label, name, address, extra, taxId }: { label: string; name: string; address: string; extra?: string; taxId: string }) {
  return (
    <div className="text-sm">
      <p className="text-muted-foreground">{label}</p>
      <p className="font-medium">{name}</p>
      {address && <p className="whitespace-pre-line">{address}</p>}
      {extra && <p>{extra}</p>}
      {taxId && <p>Tax number: {taxId}</p>}
    </div>
  );
}

export default async function InvoicePage({ params }: { params: Promise<{ invoiceId: string }> }) {
  const { invoiceId } = await params;
  const invoice = await getInvoice(invoiceId).catch(nullIfMissing);
  if (!invoice) notFound();
  const { seller, buyer, item, tax_name, tax_rate_bp } = invoice.details;
  const sign = invoice.kind === "credit_note" ? "−" : "";
  const money = (cents: number) => `${sign}${formatMoney(cents, invoice.currency)}`;
  return (
    <article className="page-container flex max-w-3xl flex-col gap-8">
      <header className="flex-between gap-4">
        <div>
          <h1 className="page-title">{invoice.kind === "credit_note" ? "Credit note" : "Tax invoice"} {invoice.number}</h1>
          <p className="text-sm text-muted-foreground">
            {new Date(invoice.issued_at).toLocaleDateString("en-IN", { dateStyle: "long", timeZone: "UTC" })}
            {invoice.for_number && ` · for invoice ${invoice.for_number}`}
          </p>
        </div>
        <PrintButton />
      </header>
      <div className="grid gap-6 sm:grid-cols-2">
        <Party address={seller.address} label="From" name={seller.name} taxId={seller.tax_id} />
        <Party address={buyer.address} extra={[buyer.region, buyer.country].filter(Boolean).join(", ")} label="To" name={buyer.name} taxId={buyer.tax_id} />
      </div>
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left">
            <th className="py-2" scope="col">Item</th>
            <th className="py-2 text-right" scope="col">Amount</th>
          </tr>
        </thead>
        <tbody className="tabular-nums">
          <tr>
            <td className="py-2">{item}</td>
            <td className="py-2 text-right">{money(invoice.total_cents - invoice.tax_cents)}</td>
          </tr>
          {tax_name && (
            <tr>
              <td className="py-2">{tax_name} ({percent(tax_rate_bp)})</td>
              <td className="py-2 text-right">{money(invoice.tax_cents)}</td>
            </tr>
          )}
        </tbody>
        <tfoot className="tabular-nums">
          <tr className="border-t border-border font-medium">
            <th className="py-2 text-left" scope="row">Total</th>
            <td className="py-2 text-right">{money(invoice.total_cents)}</td>
          </tr>
        </tfoot>
      </table>
    </article>
  );
}
