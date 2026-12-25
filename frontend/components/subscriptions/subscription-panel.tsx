"use client";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { ReasonActionButton } from "@/components/platform/reason-action-button";
import { PortalButton } from "@/components/subscriptions/portal-button";
import { cancelSubscriptionAction, changePlanAction, resumeSubscriptionAction, undoPlanChangeAction } from "@/lib/subscriptions/actions";
import type { PlanOffer, Subscription, SubscriptionAccount } from "@/lib/subscriptions/types";
import { formatDate } from "@/lib/tickets/format";

const STATUS_LABEL: Record<Subscription["status"], string> = { trialing: "Free trial", active: "Active", past_due: "Payment failed" };

const priceOf = (o: PlanOffer) => `${formatMoney(o.amount_cents, o.currency)} a ${o.interval}`;
const nameOf = (o: PlanOffer) => `${o.tier_name} ${o.interval === "year" ? "yearly" : "monthly"}`;

function statusText(s: Subscription): string {
  const end = s.period_end ? formatDate(s.period_end) : "the end of this period";
  if (s.status === "past_due") return `The last payment did not go through. You keep access until ${s.access_until ? formatDate(s.access_until) : end}.`;
  if (s.cancel_at_period_end) return `Your plan ends on ${end}. You will not be charged again.`;
  if (s.status === "trialing") return `Your trial ends on ${s.trial_end ? formatDate(s.trial_end) : end}. Then it is ${priceOf(s)}.`;
  return `${priceOf(s)}. Renews on ${end}.`;
}

export function SubscriptionPanel({ account, subscription: s }: { account: SubscriptionAccount; subscription: Subscription }) {
  const end = s.period_end ? formatDate(s.period_end) : "the end of this period";
  return (
    <section aria-label="Your subscription" className="card-base flex flex-col gap-4 p-6">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="text-lg font-semibold">{s.tier_name}</h3>
        <Badge variant={s.status === "past_due" ? "destructive" : "default"}>{STATUS_LABEL[s.status]}</Badge>
      </div>
      <p className="text-sm text-muted-foreground">{statusText(s)}</p>
      {s.pending && (
        <p className="text-sm text-muted-foreground">
          Changes to {nameOf(s.pending)} at {priceOf(s.pending)} on {end}.
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        {s.changes.map((c) => (
          <ReasonActionButton
            action={() => changePlanAction(account, c)}
            description={
              c.now
                ? `You move to ${nameOf(c)} at ${priceOf(c)} now. You are charged the difference for the rest of this period.`
                : `You keep ${s.tier_name} until ${end}, then move to ${nameOf(c)} at ${priceOf(c)}.`
            }
            key={`${c.tier_id}-${c.interval}`}
            label={`Switch to ${nameOf(c)}`}
            successMessage={c.now ? "Your plan is changing." : "Your plan will change at renewal."}
            title={`Switch to ${nameOf(c)}?`}
          />
        ))}
        {s.pending && (
          <ReasonActionButton action={() => undoPlanChangeAction(account)} description={`You stay on ${s.tier_name}.`} label="Keep this plan" successMessage="The change was cancelled." title="Cancel the plan change?" />
        )}
        {s.can_manage && <PortalButton account={account} />}
        {s.can_resume && (
          <ReasonActionButton action={() => resumeSubscriptionAction(account)} description={`Your plan renews on ${end} at ${priceOf(s)}.`} label="Resume" successMessage="Your plan will renew." title="Resume your plan?" />
        )}
        {!s.cancel_at_period_end && s.status !== "past_due" && (
          <ReasonActionButton action={() => cancelSubscriptionAction(account, false)} description={`You keep ${s.tier_name} until ${end}. Nothing is deleted.`} label="Cancel plan" successMessage="Your plan is cancelled." title="Cancel your plan?" />
        )}
        <ReasonActionButton
          action={() => cancelSubscriptionAction(account, true)}
          description="You lose the paid features right away. The time you already paid for is not refunded automatically. Your work is not deleted."
          destructive
          label="End now"
          successMessage="Your plan has ended."
          title="End your plan now?"
        />
      </div>
    </section>
  );
}
