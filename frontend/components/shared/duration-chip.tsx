import { CalendarDays } from "lucide-react";
import { formatDuration } from "@/lib/paths/duration";
import { cn } from "@/lib/utils";

/** "12 weeks" with a calendar icon, for a course or path that runs on a timeline; draws nothing without one. */
export function DurationChip({ days, className }: { days: number | null | undefined; className?: string }) {
  if (!days) return null;
  return (
    <span className={cn("flex shrink-0 items-center gap-1", className)}>
      <CalendarDays aria-hidden className="h-3.5 w-3.5" />
      {formatDuration(days)}
    </span>
  );
}
