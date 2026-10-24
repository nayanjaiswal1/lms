"use client";

import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { RevisionPanel } from "@/components/sheets/revision-panel";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import type { SheetItem } from "@/lib/server/sheets";
import { revisionState, type RevisionPhase } from "@/lib/sheets/revision";
import { cn } from "@/lib/utils";

const PHASE_CLASS: Record<RevisionPhase, string> = {
  unsolved: "text-muted-foreground",
  skipped: "text-muted-foreground/70",
  upcoming: "text-muted-foreground hover:text-foreground",
  due: "font-medium text-warning",
  overdue: "font-medium text-destructive",
  complete: "text-success",
};

/** The list-view revision control: progress and next due date; opens the full revision panel. */
export function RevisionChip({ item }: { item: SheetItem }) {
  const { intervals } = useRevisionSchedule();
  const state = revisionState(item, intervals);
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
