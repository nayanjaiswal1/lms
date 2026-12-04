"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { RevisionPanel } from "@/components/paths/revision-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import type { PathItem } from "@/lib/server/paths";
import { revisionState, type RevisionPhase } from "@/lib/paths/revision";
import { useToday } from "@/lib/paths/use-today";
import { cn } from "@/lib/utils";

const PHASE_CLASS: Record<RevisionPhase, string> = {
  unsolved: "text-muted-foreground",
  skipped: "text-muted-foreground/70",
  upcoming: "text-muted-foreground hover:text-foreground",
  due: "font-medium text-foreground",
  overdue: "font-medium text-destructive",
  complete: "text-primary",
};

/** The list-view revision control: progress and next due date; opens the full revision panel. */
export function RevisionChip({ item }: { item: PathItem }) {
  const { intervals } = useRevisionSchedule();
  const today = useToday();
  if (!today) return null;
  const state = revisionState(item, intervals, today);
  if (state.phase === "unsolved") return null;

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          aria-label={`Revision: ${state.label}. Open the revision timeline`}
          className={cn("hidden items-center border-0 p-0 text-xs tabular-nums hover:underline sm:inline-flex", PHASE_CLASS[state.phase])}
          type="button"
          variant="unstyled"
          onClick={(e) => e.stopPropagation()}
        >
          {state.label}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="max-h-112 w-80 overflow-y-auto" onClick={(e) => e.stopPropagation()}>
        <RevisionPanel item={item} />
      </PopoverContent>
    </Popover>
  );
}
