import { Clock } from "lucide-react";

import { formatLastActive } from "@/lib/mentoring/format";
import { cn } from "@/lib/utils";

const DAY_MS = 24 * 60 * 60 * 1000;

// Same 1-day / 3-day steps the mentorship escalation job uses (ESCALATION_LABEL).
const TONE_CLASS = {
  fresh: "bg-muted text-muted-foreground",
  aging: "bg-warning/10 text-warning",
  overdue: "bg-destructive/10 text-destructive",
} as const;

function tone(iso: string): keyof typeof TONE_CLASS {
  const days = (Date.now() - new Date(iso).getTime()) / DAY_MS;
  if (days < 1) return "fresh";
  return days < 3 ? "aging" : "overdue";
}

interface AgeChipProps {
  /** When the item started waiting. */
  since: string;
}

// "Waiting 2 days" chip for dashboard queues; the tone warns before the item escalates.
export function AgeChip({ since }: AgeChipProps) {
  const t = tone(since);
  return (
    <span
      className={cn("inline-flex shrink-0 items-center gap-1 rounded-sm px-1.5 py-0.5 text-xs font-medium tabular-nums", TONE_CLASS[t])}
      title={new Date(since).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" })}
    >
      <Clock aria-hidden className="h-3 w-3" />
      {formatLastActive(since)}
      {t === "overdue" && <span className="sr-only">, overdue</span>}
    </span>
  );
}
