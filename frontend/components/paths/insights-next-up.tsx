"use client";

import { ArrowUpRight, Check } from "lucide-react";
import { DifficultyBadge } from "@/components/paths/difficulty-badge";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { PathItem } from "@/lib/server/paths";

/** The one thing to do next: the first problem not solved yet, with the way to open it and to mark it solved. */
export function InsightNextUp({ item }: { item: PathItem | null }) {
  const queue = useProgressQueue();
  if (!item) {
    return (
      <section aria-label="Up next" className="card-base flex flex-col gap-1 p-5">
        <h3 className="text-sm font-semibold">Up next</h3>
        <p className="text-sm text-muted-foreground">Every problem in this path is solved.</p>
      </section>
    );
  }
  return (
    <section aria-label="Up next" className="card-base flex flex-col gap-4 p-5">
      <h3 className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Up next</h3>
      <div className="flex flex-col gap-2">
        <p className="text-lg font-semibold leading-snug text-foreground">{item.title}</p>
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          {item.difficulty && <DifficultyBadge difficulty={item.difficulty} />}
          {item.category && <span>{item.category}</span>}
        </div>
      </div>
      <div className="flex flex-wrap gap-2">
        {item.external_url && (
          <Button asChild size="sm">
            <a href={item.external_url} rel="noreferrer" target="_blank">
              Open problem
              <ArrowUpRight aria-hidden className="h-4 w-4" />
            </a>
          </Button>
        )}
        <Button size="sm" type="button" variant="outline" onClick={() => queue.enqueue(item.topic_tag, { type: "status", status: "done" })}>
          <Check aria-hidden className="h-4 w-4" />
          Mark solved
        </Button>
      </div>
    </section>
  );
}
