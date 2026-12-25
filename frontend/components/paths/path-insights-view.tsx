"use client";

import { useMemo } from "react";
import { InsightAnalytics } from "@/components/paths/insights-analytics";
import { InsightBars } from "@/components/paths/insights-bars";
import { InsightNextUp } from "@/components/paths/insights-next-up";
import { InsightQueue } from "@/components/paths/insights-queue";
import { InsightSidebar } from "@/components/paths/insights-sidebar";
import { InsightsPanel } from "@/components/paths/insights-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { buildInsights } from "@/lib/paths/insights";
import { useToday } from "@/lib/paths/use-today";
import type { PathItem } from "@/lib/server/paths";

interface PathInsightsViewProps {
  items: PathItem[];
  analytics: boolean;
}

export function PathInsightsView({ items, analytics }: PathInsightsViewProps) {
  const today = useToday();
  const { intervals } = useRevisionSchedule();
  const data = useMemo(() => (today ? buildInsights(items, intervals, today) : null), [items, intervals, today]);
  if (!data || !today) return <Skeleton className="h-96 w-full" />;
  if (data.total === 0) return <p className="py-6 text-center text-sm text-muted-foreground">This path has no problems yet.</p>;
  if (analytics) return <InsightAnalytics data={data} today={today} />;

  return (
    <div className="flex flex-col gap-5">
      <div className="grid gap-5 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-5">
          <InsightNextUp toRevise={data.toRevise} unsolved={data.unsolved} />
          <InsightQueue toRevise={data.toRevise} unsolved={data.unsolved} />
        </div>
        <InsightSidebar schedule={data.schedule} streak={data.streak} week={data.week} />
      </div>

      {data.byTopic.length > 1 && (
        <InsightsPanel caption="Solved out of total, largest topics first" title="Topic progress">
          <div className="grid gap-x-10 gap-y-3 md:grid-cols-2">
            <InsightBars rows={data.byTopic.slice(0, Math.ceil(data.byTopic.length / 2))} />
            <InsightBars rows={data.byTopic.slice(Math.ceil(data.byTopic.length / 2))} />
          </div>
        </InsightsPanel>
      )}
    </div>
  );
}
