"use client";

import { useMemo } from "react";
import { InsightActivity } from "@/components/paths/insights-activity";
import { InsightBars } from "@/components/paths/insights-bars";
import { InsightNextUp } from "@/components/paths/insights-next-up";
import { InsightRevise } from "@/components/paths/insights-revise";
import { InsightLine } from "@/components/paths/insights-line";
import { InsightRevision } from "@/components/paths/insights-revision";
import { InsightsPanel } from "@/components/paths/insights-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { buildInsights } from "@/lib/paths/insights";
import { useToday } from "@/lib/paths/use-today";
import type { PathItem } from "@/lib/server/paths";
import { cn } from "@/lib/utils";

const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;

function Figure({ label, value, tone }: { label: string; value: number; tone?: "warning" }) {
  return (
    <div className="flex flex-col">
      <dd className={cn("text-2xl font-semibold tabular-nums", tone === "warning" && value > 0 && "text-warning")}>{value}</dd>
      <dt className="text-xs text-muted-foreground">{label}</dt>
    </div>
  );
}

/** The path's learning workspace (what to do next, what to revise, activity) beside its context (progress, revision health, difficulty), then topic progress across the width. */
export function PathInsightsView({ items }: { items: PathItem[] }) {
  const today = useToday();
  const { intervals } = useRevisionSchedule();
  const data = useMemo(() => (today ? buildInsights(items, intervals, today) : null), [items, intervals, today]);
  if (!data || !today) return <Skeleton className="h-96 w-full" />;
  if (data.total === 0) return <p className="py-6 text-center text-sm text-muted-foreground">This path has no problems yet.</p>;

  const percent = Math.round((data.solved / data.total) * 100);
  const needRevising = data.buckets.overdue + data.buckets.due;
  const recent = [...data.activity.values()].reduce((sum, n) => sum + n, 0);

  return (
    <div className="flex flex-col gap-5">
      <div className="grid gap-5 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-5">
          <InsightNextUp item={data.nextUp} />

          <InsightsPanel caption={needRevising === 0 ? "Nothing to revise right now" : `${plural(needRevising, "problem")} to revise now, most overdue first`} title="Revise">
            <InsightRevise due={data.toRevise} />
          </InsightsPanel>

          <InsightsPanel caption={recent === 0 ? "Nothing done yet" : `${plural(recent, "thing")} done, solves and revisions, in the last 26 weeks`} title="Activity">
            <InsightActivity activity={data.activity} today={today} />
          </InsightsPanel>

          <InsightsPanel caption={data.series.length > 1 ? "Total solved, day by day" : "Needs a few days of history"} title="Solved over time">
            {data.series.length > 1 ? <InsightLine series={data.series} /> : <p className="py-8 text-center text-sm text-muted-foreground">Solve a problem on two different days to see the line.</p>}
          </InsightsPanel>
        </div>

        <aside className="flex min-w-0 flex-col gap-5">
          <section aria-label="Summary" className="card-base flex flex-col gap-4 p-5">
            <div className="flex items-baseline gap-3">
              <span className="text-4xl font-semibold tabular-nums leading-none">{percent}%</span>
              <span className="text-sm text-muted-foreground">
                solved · {data.solved} of {plural(data.total, "problem")}
              </span>
            </div>
            <span aria-hidden className="progress-track">
              <span className="progress-fill progress-fill-success block" style={{ "--progress": `${percent}%` } as React.CSSProperties} />
            </span>
            <dl className="grid grid-cols-3 gap-4">
              <Figure label="revisions done" value={data.revisions} />
              <Figure label="need revising" tone="warning" value={needRevising} />
              <Figure label="with notes" value={data.notes} />
            </dl>
          </section>

          <InsightsPanel caption={data.solved === 0 ? "Nothing solved yet" : "Where solved problems stand in the schedule"} title="Revision health">
            {data.solved > 0 ? <InsightRevision buckets={data.buckets} /> : <p className="py-4 text-sm text-muted-foreground">Revisions start once a problem is solved.</p>}
          </InsightsPanel>

          {data.byDifficulty.length > 0 && (
            <InsightsPanel caption="Solved out of total" title="By difficulty">
              <InsightBars rows={data.byDifficulty} />
            </InsightsPanel>
          )}
        </aside>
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
