import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CalendarDays, TrendingDown, Users } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { TREND_DAYS, trendDays, type DayStat } from "@/lib/orgs/reports";
import { getEngagement } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = {
  title: "Activity and revenue",
};

const dayLabel = new Intl.DateTimeFormat("en", { day: "numeric", month: "short", timeZone: "UTC" });
const monthLabel = new Intl.DateTimeFormat("en", { month: "short", year: "numeric", timeZone: "UTC" });

function ActiveChart({ days }: { days: DayStat[] }) {
  const peak = Math.max(1, ...days.map((d) => d.active_learners));
  const first = days[0];
  const last = days.at(-1);
  if (!first || !last) return null;
  return (
    <figure className="card-base space-y-2 p-5">
      <figcaption className="text-sm font-medium">Active learners by day (highest {peak})</figcaption>
      <svg aria-label={`Active learners from ${dayLabel.format(new Date(first.day))} to ${dayLabel.format(new Date(last.day))}`} className="h-32 w-full text-primary" preserveAspectRatio="none" role="img" viewBox={`0 0 ${days.length} 100`}>
        {days.map((d, i) => {
          const h = (d.active_learners / peak) * 100;
          return (
            <rect fill="currentColor" height={h} key={d.day} width={0.8} x={i + 0.1} y={100 - h}>
              <title>{`${dayLabel.format(new Date(d.day))}: ${d.active_learners} active, ${d.lessons_completed} lessons, ${d.quizzes_submitted} quizzes`}</title>
            </rect>
          );
        })}
      </svg>
      <div className="flex justify-between text-xs text-muted-foreground">
        <span>{dayLabel.format(new Date(first.day))}</span>
        <span>{dayLabel.format(new Date(last.day))}</span>
      </div>
    </figure>
  );
}

export default async function EngagementPage({ searchParams }: { searchParams: Promise<{ days?: string }> }) {
  const [{ days: rawDays }, myPerms] = await Promise.all([searchParams, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_REPORTS)) notFound();
  const days = trendDays(rawDays);
  const report = await getEngagement(days);
  const average = report.days.reduce((n, d) => n + d.active_learners, 0) / Math.max(1, report.days.length);
  const months = Math.max(0, ...report.cohorts.map((c) => c.retained.length));

  return (
    <div className="page-container stack-lg">
      <Breadcrumb items={[{ label: "Learner reports", href: ROUTES.ORG_REPORTS }, { label: "Activity and revenue" }]} />
      <PageHeader description="Who is learning, who stopped, and what each course earned. Days are in UTC." title="Activity and revenue">
        {TREND_DAYS.map((d) => (
          <Button asChild key={d} size="sm" variant={d === days ? "default" : "outline"}>
            <Link aria-current={d === days ? "page" : undefined} href={`${ROUTES.ORG_REPORTS_ENGAGEMENT}?days=${d}`}>{d} days</Link>
          </Button>
        ))}
      </PageHeader>

      <div className="grid-responsive-4">
        <StatCard icon={Users} label="Monthly active" unit={`${report.previous_active} in the 30 days before`} value={String(report.monthly_active)} />
        <StatCard icon={CalendarDays} label="Daily average" unit={`over ${days} days`} value={average.toFixed(1)} />
        <StatCard icon={TrendingDown} label="Stopped learning" unit="active before, not in the last 30 days" value={String(report.churned)} />
      </div>

      <ActiveChart days={report.days} />

      <section className="space-y-3">
        <h2 className="subsection-title">Learners who came back</h2>
        {report.cohorts.length === 0 ? (
          <p className="text-sm text-muted-foreground">No activity recorded yet.</p>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-muted-foreground">
                  <th className="py-2 pr-4 font-medium">First active</th>
                  <th className="py-2 pr-4 font-medium">Learners</th>
                  {Array.from({ length: Math.max(0, months - 1) }, (_, i) => (
                    <th className="py-2 pr-4 font-medium" key={i}>Month {i + 1}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {report.cohorts.map((c) => (
                  <tr className="border-t border-border tabular-nums" key={c.month}>
                    <td className="py-2 pr-4">{monthLabel.format(new Date(c.month))}</td>
                    <td className="py-2 pr-4">{c.learners}</td>
                    {Array.from({ length: Math.max(0, months - 1) }, (_, i) => {
                      const back = c.retained[i + 1];
                      return <td className="py-2 pr-4" key={i}>{back === undefined ? "—" : `${Math.round((back / c.learners) * 100)}%`}</td>;
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>

      <section className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="subsection-title">Revenue by course</h2>
          {report.revenue.length > 0 && (
            <Button asChild size="sm" variant="outline">
              <a download href={`/api/org-reports/export?kind=revenue&days=${days}`}>Export CSV</a>
            </Button>
          )}
        </div>
        {report.revenue.length === 0 ? (
          <p className="text-sm text-muted-foreground">No sales in this period.</p>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-muted-foreground">
                  {["Course", "Instructor", "Sales", "Gross", "Refunds", "Net", "Instructor share", "Paid out", "In progress", "Not paid yet"].map((h) => (
                    <th className="py-2 pr-4 font-medium" key={h}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {report.revenue.map((r) => (
                  <tr className="border-t border-border tabular-nums" key={`${r.course_id}-${r.currency}`}>
                    <td className="py-2 pr-4">{r.course}</td>
                    <td className="py-2 pr-4">{r.instructor || "—"}</td>
                    <td className="py-2 pr-4">{r.sales}</td>
                    <td className="py-2 pr-4">{formatMoney(r.gross_cents, r.currency)}</td>
                    <td className="py-2 pr-4">{formatMoney(r.refund_cents, r.currency)} ({r.refunds})</td>
                    <td className="py-2 pr-4 font-medium">{formatMoney(r.net_cents, r.currency)}</td>
                    <td className="py-2 pr-4">{formatMoney(r.share_cents, r.currency)}</td>
                    <td className="py-2 pr-4">{formatMoney(r.paid_cents, r.currency)}</td>
                    <td className="py-2 pr-4">{formatMoney(r.paying_cents, r.currency)}</td>
                    <td className="py-2 pr-4">{formatMoney(r.unpaid_cents, r.currency)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>
    </div>
  );
}
