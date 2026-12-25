"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { joinReferralsAction } from "@/lib/billing/actions";
import { percent, type EarningsOverview } from "@/lib/billing/types";

interface ReferralCardProps {
  affiliate: EarningsOverview["affiliate"];
  currency: string;
}

export function ReferralCard({ affiliate: a, currency }: ReferralCardProps) {
  const [pending, start] = useTransition();
  if (!a.enabled) return null;
  const reward = a.commission_type === "percentage" ? `${percent(a.commission_value)} of what they pay` : `${formatMoney(a.commission_value, currency)} for each course they buy`;
  const rate = a.clicks > 0 ? Math.round((a.conversions / a.clicks) * 100) : 0;
  return (
    <section className="card-base flex flex-col gap-4 p-5">
      <div>
        <h3 className="subsection-title">Invite others</h3>
        <p className="text-sm text-muted-foreground">You get {reward} within {a.cookie_days} days of opening your link.</p>
      </div>
      {a.code ? (
        <>
          <div className="flex flex-wrap items-center gap-3">
            <code className="min-w-0 break-all rounded-md bg-muted px-3 py-2 text-sm">{a.link}</code>
            <CopyButton label="Copy link" value={a.link} />
          </div>
          <p className="text-sm text-muted-foreground">
            {a.clicks} clicks · {a.signups} sign-ups · {a.conversions} sales · {rate}% of clicks led to a sale
          </p>
        </>
      ) : (
        <Button
          className="self-start"
          disabled={pending}
          onClick={() =>
            start(async () => {
              const { error } = await joinReferralsAction();
              if (error) toast.error(error);
            })
          }
        >
          Get my link
        </Button>
      )}
    </section>
  );
}
