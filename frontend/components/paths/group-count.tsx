"use client";

import { useOptimisticItems } from "@/components/paths/progress-sync-context";
import { cn } from "@/lib/utils";
import type { PathItem } from "@/lib/server/paths";

interface GroupCountProps {
  /** The group's items; solved ones follow ticks as they are made. */
  items: PathItem[];
  className?: string;
}

/** "solved / total" chip for a group, in the Categories list and on each group header. */
export function GroupCount({ items, className }: GroupCountProps) {
  const solved = useOptimisticItems(items).filter((i) => i.status === "done").length;
  return (
    <span
      aria-label={`${solved} of ${items.length} solved`}
      className={cn("rounded-full px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground", className)}
    >
      {solved} / {items.length}
    </span>
  );
}
