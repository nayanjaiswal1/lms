import type { Tally } from "@/lib/paths/insights";
import { cn } from "@/lib/utils";

interface InsightBarsProps {
  rows: Tally[];
  /** Fill class for the filled part; the track is the muted one. */
  fillClass?: string;
}

/** Done out of total per row: a thin bar from the baseline, the count at its end. */
export function InsightBars({ rows, fillClass = "progress-fill-success" }: InsightBarsProps) {
  return (
    <ul className="flex flex-col gap-3">
      {rows.map((row) => (
        <li className="flex items-center gap-3 text-sm" key={row.label} title={`${row.label}: ${row.done} of ${row.total} solved`}>
          <span className="w-28 shrink-0 truncate text-muted-foreground">{row.label}</span>
          <span aria-hidden className="progress-track flex-1">
            <span className={cn("progress-fill block", fillClass)} style={{ "--progress": `${row.total ? (row.done / row.total) * 100 : 0}%` } as React.CSSProperties} />
          </span>
          <span className="w-14 shrink-0 text-right tabular-nums text-foreground">
            {row.done}
            <span className="text-muted-foreground">/{row.total}</span>
          </span>
        </li>
      ))}
    </ul>
  );
}
