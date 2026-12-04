import type { Metadata } from "next";

import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { AI_USAGE_DEFAULT_DAYS, AI_USAGE_RANGE_OPTIONS, budgetUsedPct, formatCount, formatUsd, type AiUsageOrg } from "@/lib/platform-ai-usage";
import { apiGet } from "@/lib/server/api";
import { isCurrentUserPlatformOwner, requirePlatformStaff } from "@/lib/server/auth";
import { BudgetForm } from "../../budget-form";
import { RangeFilter } from "../../range-filter";

export const metadata: Metadata = { title: "AI usage by org — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformAiUsageOrgsPage({ searchParams }: { searchParams: Promise<{ days?: string }> }) {
  await requirePlatformStaff();
  const owner = await isCurrentUserPlatformOwner();
  const sp = await searchParams;
  const days = AI_USAGE_RANGE_OPTIONS.find((o) => o.value === sp.days)?.value ?? AI_USAGE_DEFAULT_DAYS;
  const { items } = await apiGet<{ items: AiUsageOrg[] }>(`/api/admin/platform/ai-usage/orgs?days=${days}`);

  return (
    <>
      <RangeFilter />
      <p className="mt-3 text-sm text-muted-foreground">
        The 100 orgs that spent most in the range, plus any org with a budget. A budget is a monthly USD cap (UTC month): once an
        org reaches it, its AI features stop until next month. Platform staff and the org&apos;s admins are alerted at 80% and 100%.
        {!owner && " Only the platform owner can change budgets."}
      </p>
      {items.length === 0 ? (
        <div className="empty-state mt-6">
          <p className="text-muted-foreground">No org has used AI in this range.</p>
        </div>
      ) : (
        <section className="mt-6">
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                  <th className="pb-2 pr-6 font-medium">Org</th>
                  <th className="pb-2 pr-6 text-right font-medium">Calls</th>
                  <th className="pb-2 pr-6 text-right font-medium">Quota / budget hits</th>
                  <th className="pb-2 pr-6 text-right font-medium">Cost in range</th>
                  <th className="pb-2 pr-6 text-right font-medium">This month</th>
                  <th className="pb-2 text-right font-medium">Monthly budget (USD)</th>
                </tr>
              </thead>
              <tbody>
                {items.map((o) => (
                  <tr className="whitespace-nowrap border-b border-border last:border-0" key={o.org_id}>
                    <td className="py-3 pr-6 font-medium">{o.org_name}</td>
                    <td className="py-3 pr-6 text-right tabular-nums">{formatCount(o.calls)}</td>
                    <td className="py-3 pr-6 text-right tabular-nums">
                      {formatCount(o.quota_hits)} / {formatCount(o.budget_hits)}
                    </td>
                    <td className="py-3 pr-6 text-right tabular-nums">{formatUsd(o.cost_micros)}</td>
                    <td className="py-3 pr-6 text-right tabular-nums">
                      {formatUsd(o.month_spent_micros)}
                      {o.budget_micros !== null && (
                        <span className="ml-1 text-xs text-muted-foreground">
                          of {formatUsd(o.budget_micros)} ({budgetUsedPct(o)}%)
                        </span>
                      )}
                    </td>
                    <td className="py-3 text-right tabular-nums">
                      {owner ? (
                        <BudgetForm
                          budgetUsd={o.budget_micros === null ? null : o.budget_micros / 1_000_000}
                          orgId={o.org_id}
                          orgName={o.org_name}
                        />
                      ) : o.budget_micros === null ? (
                        <span className="text-muted-foreground">No limit</span>
                      ) : (
                        formatUsd(o.budget_micros)
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        </section>
      )}
    </>
  );
}
