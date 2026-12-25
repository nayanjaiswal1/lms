"use client";

import { parseAsStringLiteral, useQueryState } from "nuqs";
import { InsightQueueRow } from "@/components/paths/insights-queue-row";
import { InsightsPanel } from "@/components/paths/insights-panel";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { INSIGHT_QUEUE_OPTIONS } from "@/lib/constants";
import type { Insights } from "@/lib/paths/insights";

const SHOWN = 8;
const QUEUES = ["continue", "review", "all"] as const;
const EMPTY = {
  continue: "Every problem in this path is solved.",
  review: "Nothing to revise right now.",
  all: "Nothing left to solve or revise right now.",
} as const;

export function InsightQueue({ toRevise, unsolved }: Pick<Insights, "toRevise" | "unsolved">) {
  const [queue, setQueue] = useQueryState("queue", parseAsStringLiteral(QUEUES).withDefault("continue"));
  const review = toRevise.map(({ item, daysUntil }) => ({ item, daysUntil: daysUntil as number | null }));
  const open = unsolved.map((item) => ({ item, daysUntil: null as number | null }));
  const rows = { continue: open, review, all: [...review, ...open] }[queue];
  return (
    <InsightsPanel caption={`${unsolved.length} to solve, ${toRevise.length} to revise`} title="Your queue">
      <Segmented ariaLabel="Queue" options={INSIGHT_QUEUE_OPTIONS} showLabels value={queue} onChange={(next) => void setQueue(next)} />
      {rows.length === 0 ? (
        <p className="py-2 text-sm text-muted-foreground">{EMPTY[queue]}</p>
      ) : (
        <ul className="flex flex-col divide-y divide-border">
          {rows.slice(0, SHOWN).map((row) => (
            <InsightQueueRow {...row} key={row.item.id} />
          ))}
        </ul>
      )}
      {rows.length > SHOWN && <p className="text-xs text-muted-foreground">+ {rows.length - SHOWN} more in the full list</p>}
    </InsightsPanel>
  );
}
