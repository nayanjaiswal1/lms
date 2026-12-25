import { InsightQueueRow } from "@/components/paths/insights-queue-row";
import { InsightsPanel } from "@/components/paths/insights-panel";
import type { Insights } from "@/lib/paths/insights";

const MAX_DUE = 3;

export function InsightNextUp({ toRevise, unsolved }: Pick<Insights, "toRevise" | "unsolved">) {
  const due = toRevise.slice(0, MAX_DUE);
  const next = unsolved.slice(0, 1);
  const caption = due.length > 0 ? "Revise these first, most overdue on top" : next.length > 0 ? "Nothing to revise, so take the next problem" : "Every problem is solved and nothing is due";
  return (
    <InsightsPanel caption={caption} title="Next up">
      {(due.length > 0 || next.length > 0) && (
        <ul className="flex flex-col divide-y divide-border">
          {due.length > 0
            ? due.map(({ item, daysUntil }) => <InsightQueueRow daysUntil={daysUntil} item={item} key={item.id} />)
            : next.map((item) => <InsightQueueRow daysUntil={null} item={item} key={item.id} />)}
        </ul>
      )}
    </InsightsPanel>
  );
}
