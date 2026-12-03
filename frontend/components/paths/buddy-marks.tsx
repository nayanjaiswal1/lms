"use client";

import { BuddyDetail } from "@/components/paths/buddy-detail";
import { useBuddyMarks } from "@/components/paths/buddy-marks-context";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { cn } from "@/lib/utils";

/** On an item row: an avatar (the buddy's initial) for each buddy who finished it (filled) or is up to it next (outlined). Click one for everything about that buddy. Nothing when buddies are hidden. */
export function BuddyMarks({ topicTag }: { topicTag: string }) {
  const { show, marksFor, progressOf } = useBuddyMarks();
  const marks = show ? marksFor(topicTag) : [];
  if (marks.length === 0) return null;
  return (
    <span className="inline-flex items-center gap-1">
      {marks.map((m) => {
        const progress = progressOf(m.buddyId);
        return (
          <Popover key={`${m.buddyId}-${m.kind}`}>
            <PopoverTrigger asChild>
              <Button
                aria-label={m.label}
                className={cn(
                  "inline-flex h-6 w-6 items-center justify-center rounded-full text-xs font-medium leading-none",
                  m.kind === "done" ? "bg-primary text-primary-foreground" : "border border-primary text-foreground",
                )}
                title={m.label}
                type="button"
                variant="unstyled"
                onClick={(e) => e.stopPropagation()}
              >
                {m.name.slice(0, 1).toUpperCase()}
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" className="max-h-[80vh] w-80 overflow-y-auto" onClick={(e) => e.stopPropagation()}>
              {progress && <BuddyDetail progress={progress} />}
            </PopoverContent>
          </Popover>
        );
      })}
    </span>
  );
}
