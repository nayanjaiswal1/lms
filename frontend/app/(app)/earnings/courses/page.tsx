import type { Metadata } from "next";
import { SettingsFrame } from "@/components/settings/settings-frame";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { RevenueTable } from "@/components/shared/revenue-table";
import { TrendDaysSwitch } from "@/components/shared/trend-days-switch";
import { getMyCourseRevenue } from "@/lib/billing/server";
import { trendDays } from "@/lib/orgs/reports";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Earnings by course" };

export default async function CourseEarningsPage({ searchParams }: { searchParams: Promise<{ days?: string }> }) {
  const days = trendDays((await searchParams).days);
  const rows = await getMyCourseRevenue(days);
  return (
    <SettingsFrame>
      <div className="flex flex-col gap-6">
        <Breadcrumb items={[{ label: "Earnings", href: ROUTES.EARNINGS }, { label: "By course" }]} />
        <header className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h2 className="section-title">Earnings by course</h2>
            <p className="text-sm text-muted-foreground">Sales you earn from, before tax, in the last {days} days. A refund after a payout shows as a minus and comes off your next one.</p>
          </div>
          <div className="flex flex-wrap gap-2">
            <TrendDaysSwitch days={days} href={ROUTES.EARNINGS_COURSES} />
          </div>
        </header>
        <RevenueTable rows={rows} />
      </div>
    </SettingsFrame>
  );
}
