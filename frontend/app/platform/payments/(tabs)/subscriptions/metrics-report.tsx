import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { SubscriptionReport } from "@/lib/subscriptions/types";

export function MetricsReport({ report }: { report: SubscriptionReport }) {
  if (report.metrics.length === 0) {
    return (
      <div className="empty-state">
        <p className="text-muted-foreground">No subscriptions yet. Monthly revenue, churn and lifetime value show here after the first one.</p>
      </div>
    );
  }
  return (
    <section aria-labelledby="metrics" className="space-y-4">
      <div className="space-y-1">
        <h2 className="section-title" id="metrics">Recurring revenue</h2>
        <p className="text-sm text-muted-foreground">
          Yearly plans count as one twelfth per month. Trials are not in MRR. Churn is the share of customers paying {report.days} days ago who have since left.
        </p>
      </div>
      {report.metrics.map((m) => (
        <div className="grid-stats" key={m.currency}>
          {[
            { label: `MRR · ${m.currency}`, value: formatMoney(m.mrr_cents, m.currency), hint: `${m.paying} paying, ${m.past_due} with a failed payment` },
            { label: "Active trials", value: String(m.active_trials), hint: "Not paying yet" },
            { label: `Churn, ${report.days} days`, value: m.churn_percent === null ? "Not enough data" : `${m.churn_percent}%`, hint: `${m.churned} of ${m.paying_at_start} left` },
            { label: "Lifetime value", value: m.ltv_cents === null ? "Not enough data" : formatMoney(m.ltv_cents, m.currency), hint: m.arpu_cents === null ? "No paying customers" : `${formatMoney(m.arpu_cents, m.currency)} a month each` },
          ].map((s) => (
            <div className="card-base p-4" key={s.label}>
              <p className="text-xs text-muted-foreground">{s.label}</p>
              <p className="mt-1 text-xl font-semibold tabular-nums">{s.value}</p>
              <p className="mt-1 text-xs text-muted-foreground">{s.hint}</p>
            </div>
          ))}
        </div>
      ))}
      {report.revenue_by_plan.length > 0 && (
        <>
          <p className="text-sm text-muted-foreground" id="revenue-by-plan">Payments received by plan in the last {report.days} days, minus refunds</p>
          <ResponsiveTable>
            <table aria-labelledby="revenue-by-plan" className="w-full text-sm">
              <thead>
                <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                  <th className="pb-2 pr-6 font-medium">Plan</th>
                  <th className="pb-2 pr-6 font-medium">Billing</th>
                  <th className="pb-2 pr-6 text-right font-medium">Payments</th>
                  <th className="pb-2 text-right font-medium">Revenue</th>
                </tr>
              </thead>
              <tbody>
                {report.revenue_by_plan.map((r) => (
                  <tr className="border-b border-border last:border-0" key={`${r.tier_id}-${r.interval}-${r.currency}`}>
                    <td className="py-3 pr-6">{r.tier_name}</td>
                    <td className="py-3 pr-6">{r.interval === "year" ? "Yearly" : "Monthly"}</td>
                    <td className="py-3 pr-6 text-right tabular-nums">{r.payments}</td>
                    <td className="py-3 text-right font-medium tabular-nums">{formatMoney(r.revenue_cents, r.currency)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        </>
      )}
    </section>
  );
}
