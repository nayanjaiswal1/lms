import Link from "next/link";
import type { LucideIcon } from "lucide-react";

import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { cn } from "@/lib/utils";

export interface StatTileData {
  label: string;
  value: string | number;
  icon?: LucideIcon;
  /** Short secondary line under the value. */
  hint?: string;
  /** Marks a count that needs action (warning tint). */
  attention?: boolean;
  href?: string;
}

// Shared KPI row for the role dashboards. Icon chip + label, big number, optional hint.
export function StatTiles({ tiles }: { tiles: StatTileData[] }) {
  return (
    <div className="grid-stats">
      {tiles.map((t) => {
        const Icon = t.icon;
        const body = (
          <>
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              {Icon && (
                <span
                  aria-hidden
                  className={cn(
                    "flex h-7 w-7 shrink-0 items-center justify-center rounded-md",
                    t.attention ? "bg-warning/10 text-warning" : "bg-primary/10 text-primary",
                  )}
                >
                  <Icon className="h-4 w-4" />
                </span>
              )}
              <span className="truncate">{t.label}</span>
            </div>
            <p className="mt-3 text-3xl font-bold tabular-nums tracking-tight">{t.value}</p>
            {t.hint && <p className="mt-1 truncate text-xs text-muted-foreground">{t.hint}</p>}
          </>
        );
        return t.href ? (
          <Link className="card-base card-interactive min-w-0 p-4 sm:p-5" href={t.href} key={t.label}>{body}</Link>
        ) : (
          <div className="card-base min-w-0 p-4 sm:p-5" key={t.label}>{body}</div>
        );
      })}
    </div>
  );
}

export function StatTilesSkeleton({ count = 4 }: { count?: number }) {
  return (
    <div className="grid-stats">
      {Array.from({ length: count }).map((_, i) => (
        <Skeleton className="h-28" key={i} />
      ))}
    </div>
  );
}

export function ListSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="flex flex-col gap-3">
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton className="h-16" key={i} />
      ))}
    </div>
  );
}
