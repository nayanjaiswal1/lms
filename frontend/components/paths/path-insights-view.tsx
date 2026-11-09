"use client";

import { useMemo } from "react";
import { InsightActivity } from "@/components/paths/insights-activity";
import { InsightBars } from "@/components/paths/insights-bars";
import { InsightLine } from "@/components/paths/insights-line";
import { InsightRevision } from "@/components/paths/insights-revision";
import { InsightsPanel } from "@/components/paths/insights-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { Skeleton } from "@/components/ui/skeleton";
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

/** Every number about this path in one place: progress, activity, revision health, topics and difficulty. */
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
      <section aria-label="Summary" className="card-base flex flex-col gap-5 p-5">
        <div className="flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
          <div className="flex items-baseline gap-3">
            <span className="text-5xl font-semibold tabular-nums leading-none">{percent}%</span>
            <span className="text-sm text-muted-foreground">
              solved · {data.solved} of {plural(data.total, "problem")}
            </span>
          </div>
          <dl className="flex gap-8">
            <Figure label="revisions done" value={data.revisions} />
            <Figure label="need revising" tone="warning" value={needRevising} />
            <Figure label="with notes" value={data.notes} />
          </dl>
        </div>
        <span aria-hidden className="progress-track">
          <span className="progress-fill progress-fill-success block" style={{ "--progress": `${percent}%` } as React.CSSProperties} />
        </span>
      </section>

      <InsightsPanel caption={recent === 0 ? "Nothing done yet" : `${plural(recent, "thing")} done, solves and revisions, in the last 26 weeks`} title="Activity">
        <InsightActivity activity={data.activity} today={today} />
      </InsightsPanel>

      <div className="grid gap-5 lg:grid-cols-2">
        <InsightsPanel caption={data.series.length > 1 ? "Total solved, day by day" : "Needs a few days of history"} title="Solved over time">
          {data.series.length > 1 ? <InsightLine series={data.series} /> : <p className="py-8 text-center text-sm text-muted-foreground">Solve a problem on two different days to see the line.</p>}
        </InsightsPanel>
        <InsightsPanel caption={data.solved === 0 ? "Nothing solved yet" : needRevising > 0 ? `${plural(needRevising, "problem")} to revise now` : "Nothing to revise right now"} title="Revision">
          {data.solved > 0 ? <InsightRevision buckets={data.buckets} /> : <p className="py-8 text-center text-sm text-muted-foreground">Revisions start once a problem is solved.</p>}
        </InsightsPanel>
      </div>

      {(data.byTopic.length > 1 || data.byDifficulty.length > 0) && (
        <div className="grid gap-5 lg:grid-cols-2">
          {data.byTopic.length > 1 && (
            <InsightsPanel caption="Solved out of total, largest topics first" title="By topic">
              <InsightBars rows={data.byTopic} />
            </InsightsPanel>
          )}
          {data.byDifficulty.length > 0 && (
            <InsightsPanel caption="Solved out of total" title="By difficulty">
              <InsightBars rows={data.byDifficulty} />
            </InsightsPanel>
          )}
        </div>
      )}
    </div>
  );
}
