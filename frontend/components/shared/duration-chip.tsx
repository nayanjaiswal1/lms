"use client";

import { CalendarDays } from "lucide-react";
import { useI18n } from "@/lib/i18n/context";
import { formatDuration } from "@/lib/paths/duration";
import { cn } from "@/lib/utils";

export function DurationChip({ days, className }: { days: number | null | undefined; className?: string }) {
  const i18n = useI18n();
  if (!days) return null;
  return (
    <span className={cn("flex shrink-0 items-center gap-1", className)}>
      <CalendarDays aria-hidden className="h-3.5 w-3.5" />
      {formatDuration(days, i18n)}
    </span>
  );
}
