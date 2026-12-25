import type { Metadata } from "next";

import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getMonthlyRecap } from "@/lib/server/weekly-recap";

import { RecapStats } from "../../_components/recap-stats";
import { RecapStreaks } from "../../_components/recap-streaks";
import { RecapToolbar } from "../../_components/recap-toolbar";

export const metadata: Metadata = { title: "Monthly report" };

const monthLabel = new Intl.DateTimeFormat("en", { month: "long", year: "numeric", timeZone: "UTC" });

export default async function MonthlyRecapPage({ searchParams }: { searchParams: Promise<{ month?: string }> }) {
  await requireAnyPermission([PERMISSIONS.CONTENT.SRS]);
  const recap = await getMonthlyRecap((await searchParams).month);

  return (
    <div className="flex flex-col gap-4">
      <RecapToolbar current={recap.month} next={recap.next_month} period="month" previous={recap.prev_month}>
        {monthLabel.format(new Date(recap.start))}, compared with {recap.next_month ? "the month before" : "the same part of the month before"}.
      </RecapToolbar>
      {recap.stats.length === 0 && recap.streaks.length === 0 && <p className="empty-state text-muted-foreground">Nothing recorded this month.</p>}
      <RecapStats period="month" stats={recap.stats} />
      <RecapStreaks streaks={recap.streaks} />
    </div>
  );
}
