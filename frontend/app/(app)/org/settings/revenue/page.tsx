import type { Metadata } from "next";
import { getOrgPayouts, getRevenueSettings } from "@/lib/billing/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { PayoutQueue } from "./payout-queue";
import { RevenueSettingsForm } from "./revenue-settings-form";

export const metadata: Metadata = { title: "Revenue and payouts" };

export default async function RevenueSettingsPage() {
  await requireAnyPermission([PERMISSIONS.ADMIN.MANAGE_ORG]);
  const [settings, payouts, currency] = await Promise.all([getRevenueSettings(), getOrgPayouts(), getPaymentsCurrency()]);
  return (
    <div className="flex flex-col gap-10">
      <section className="flex flex-col gap-4">
        <h2 className="section-title">Payouts</h2>
        <p className="text-sm text-muted-foreground">Send the money yourself, then mark each payout as paid.</p>
        <PayoutQueue page={payouts} />
      </section>
      <section className="flex flex-col gap-4">
        <h2 className="section-title">Revenue settings</h2>
        <RevenueSettingsForm currency={currency} initial={settings} />
      </section>
    </div>
  );
}
