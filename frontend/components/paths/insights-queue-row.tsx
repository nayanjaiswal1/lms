"use client";

import { ArrowUpRight, Check } from "lucide-react";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { PathItem } from "@/lib/server/paths";
import { cn } from "@/lib/utils";

interface InsightQueueRowProps {
  item: PathItem;
  daysUntil: number | null;
}

const when = (days: number) => (days === 0 ? "Due today" : `${-days} ${days === -1 ? "day" : "days"} overdue`);

export function InsightQueueRow({ item, daysUntil }: InsightQueueRowProps) {
  const queue = useProgressQueue();
  const due = daysUntil !== null;
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 py-2">
      <div className="flex min-w-0 flex-1 basis-40 flex-col">
        <span className="truncate text-sm text-foreground">{item.title}</span>
        <span className={cn("truncate text-xs", due && daysUntil < 0 ? "text-destructive" : "text-muted-foreground")}>{due ? when(daysUntil) : (item.category ?? "Not solved yet")}</span>
      </div>
      <div className="flex gap-2">
        {item.external_url && (
          <Button asChild size="sm" variant={due ? "default" : "outline"}>
            <a aria-label={`${due ? "Review" : "Open"} ${item.title}`} href={item.external_url} rel="noreferrer" target="_blank">
              {due ? "Review now" : "Open"}
              <ArrowUpRight aria-hidden className="h-4 w-4" />
            </a>
          </Button>
        )}
        <Button
          aria-label={`Mark ${item.title} ${due ? "revised today" : "solved"}`}
          size="sm"
          type="button"
          variant="outline"
          onClick={() => queue.enqueue(item.topic_tag, due ? { type: "review_add" } : { type: "status", status: "known" })}
        >
          <Check aria-hidden className="h-4 w-4" />
          {due ? "Revised" : "Solved"}
        </Button>
      </div>
    </li>
  );
}
