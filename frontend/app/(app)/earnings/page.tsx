import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { SettingsFrame } from "@/components/settings/settings-frame";
import { getEarningEntries, getEarnings, getMyPayouts } from "@/lib/billing/server";
import { SOURCE_LABELS } from "@/lib/billing/types";
import ROUTES from "@/lib/routes";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { EntryList, PayoutList } from "./earning-lists";
import { PayoutMethodForm, RequestPayoutButton } from "./payout-forms";
import { ReferralCard } from "./referral-card";

export const metadata: Metadata = { title: "Earnings" };

function Amount({ label, value }: { label: string; value: string }) {
  return (
    <div className="card-base p-4">
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="text-xl font-semibold tabular-nums">{value}</p>
    </div>
  );
}

export default async function EarningsPage() {
  const [overview, entries, payouts, currency] = await Promise.all([getEarnings(), getEarningEntries(), getMyPayouts(), getPaymentsCurrency()]);
  return (
    <SettingsFrame>
      <div className="flex flex-col gap-10">
        <header>
          <h2 className="section-title">Earnings</h2>
          <p className="text-sm text-muted-foreground">
            Money from course sales is paid out on the 1st of each month once your balance reaches {formatMoney(overview.min_payout_cents, currency)}. You can ask for referral money at any time.
          </p>
        </header>
        {overview.balances.map((b) => (
          <section className="flex flex-col gap-4" key={`${b.source}-${b.currency}`}>
            <div className="flex-between gap-4">
              <h3 className="subsection-title">{SOURCE_LABELS[b.source]}</h3>
              <div className="flex flex-wrap gap-2">
                {b.source === "instructor" && (
                  <Button asChild size="sm" variant="outline">
                    <Link href={ROUTES.EARNINGS_COURSES}>See by course</Link>
                  </Button>
                )}
                {overview.has_payout_method && b.available_cents >= overview.min_payout_cents && <RequestPayoutButton source={b.source} />}
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              <Amount label="Ready to pay out" value={formatMoney(b.available_cents, b.currency)} />
              <Amount label="On hold" value={formatMoney(b.held_cents, b.currency)} />
              <Amount label="In payouts" value={formatMoney(b.paid_cents, b.currency)} />
              <Amount label="Total earned" value={formatMoney(b.earned_cents, b.currency)} />
            </div>
          </section>
        ))}
        <ReferralCard affiliate={overview.affiliate} currency={currency} />
        <PayoutMethodForm saved={overview.has_payout_method} />
        <PayoutList page={payouts} />
        <EntryList page={entries} />
      </div>
    </SettingsFrame>
  );
}
