"use client";

import { Check } from "lucide-react";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { RevisionDue } from "@/lib/paths/insights";
import { cn } from "@/lib/utils";

const SHOWN = 6;

const when = (days: number) => (days === 0 ? "due today" : `${-days} ${days === -1 ? "day" : "days"} overdue`);

/** Revisions that can be logged now: one tap records it as done today, no trip through the sheet. */
export function InsightRevise({ due }: { due: RevisionDue[] }) {
  const queue = useProgressQueue();
  if (due.length === 0) return <p className="py-2 text-sm text-muted-foreground">Nothing to revise right now.</p>;
  return (
    <div className="flex flex-col gap-2">
      <ul className="flex flex-col divide-y divide-border">
        {due.slice(0, SHOWN).map(({ item, daysUntil }) => (
          <li className="flex items-center gap-3 py-2" key={item.id}>
            <div className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-sm text-foreground">{item.title}</span>
              <span className={cn("text-xs", daysUntil < 0 ? "text-destructive" : "text-muted-foreground")}>{when(daysUntil)}</span>
            </div>
            <Button size="sm" type="button" variant="outline" onClick={() => queue.enqueue(item.topic_tag, { type: "review_add" })}>
              <Check aria-hidden className="h-4 w-4" />
              Revised today
            </Button>
          </li>
        ))}
      </ul>
      {due.length > SHOWN && <p className="text-xs text-muted-foreground">+ {due.length - SHOWN} more in the table view</p>}
    </div>
  );
}
