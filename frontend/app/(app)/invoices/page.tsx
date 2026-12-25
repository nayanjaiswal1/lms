import type { Metadata } from "next";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { BillingProfileForm } from "@/components/billing/billing-profile-form";
import { SettingsFrame } from "@/components/settings/settings-frame";
import { getBillingProfile, getMyGifts, getMyInvoices } from "@/lib/billing/server";
import { InvoiceList } from "./invoice-list";

export const metadata: Metadata = { title: "Invoices and gifts" };

const GIFT_LABELS = { active: "Not used yet", redeemed: "Used", void: "Refunded" } as const;

export default async function InvoicesPage() {
  const [profile, invoices, gifts] = await Promise.all([getBillingProfile(), getMyInvoices(), getMyGifts()]);
  return (
    <SettingsFrame>
      <div className="flex flex-col gap-10">
        <section className="flex flex-col gap-4">
          <h2 className="section-title">Invoices</h2>
          <InvoiceList page={invoices} />
        </section>
        {gifts.length > 0 && (
          <section className="flex flex-col gap-4">
            <h2 className="section-title">Gifts you bought</h2>
            <ul className="flex flex-col gap-3">
              {gifts.map((g) => (
                <li className="card-base flex flex-wrap items-center justify-between gap-3 p-4" key={g.id}>
                  <div>
                    <p className="font-medium">{g.course_title}</p>
                    <p className="text-sm text-muted-foreground">For {g.recipient_email}</p>
                  </div>
                  <div className="flex items-center gap-3">
                    <Badge variant="secondary">{GIFT_LABELS[g.status]}</Badge>
                    {g.status === "active" && <CopyButton label="Copy code" value={g.code} />}
                  </div>
                </li>
              ))}
            </ul>
          </section>
        )}
        <section className="flex flex-col gap-4">
          <h2 className="section-title">Billing address</h2>
          <p className="text-sm text-muted-foreground">We use it to work out tax and print it on new invoices.</p>
          <BillingProfileForm initial={profile} />
        </section>
      </div>
    </SettingsFrame>
  );
}
