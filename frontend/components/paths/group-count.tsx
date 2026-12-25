"use client";

import { useOptimisticItems } from "@/components/paths/progress-sync-context";
import { cn } from "@/lib/utils";
import type { PathItem } from "@/lib/server/paths";
import { isDone } from "@/lib/paths/status";
import { useI18n } from "@/lib/i18n/context";

interface GroupCountProps {
  items: PathItem[];
  className?: string;
  verb?: string;
}

export function GroupCount({ items, className, verb }: GroupCountProps) {
  const { t } = useI18n();
  const solved = useOptimisticItems(items).filter((i) => isDone(i.status)).length;
  return (
    <span
      aria-label={t("{done} of {total} {verb}", { done: solved, total: items.length, verb: verb ?? t("solved") })}
      className={cn("rounded-full px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground", className)}
    >
      {solved} / {items.length}
    </span>
  );
}
