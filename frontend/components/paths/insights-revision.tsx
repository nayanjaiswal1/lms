import type { Insights, RevisionBucket } from "@/lib/paths/insights";
import { cn } from "@/lib/utils";

const BUCKETS: { key: RevisionBucket; label: string; fill: string }[] = [
  { key: "overdue", label: "Overdue", fill: "bg-destructive" },
  { key: "due", label: "Due today", fill: "bg-warning" },
  { key: "upcoming", label: "Scheduled", fill: "bg-foreground/30" },
  { key: "complete", label: "All revisions done", fill: "bg-success" },
  { key: "skipped", label: "No revision needed", fill: "bg-muted-foreground/30" },
];

/** Where the solved problems stand in the revision schedule: one segmented bar, then the counts. */
export function InsightRevision({ buckets }: { buckets: Insights["buckets"] }) {
  const shown = BUCKETS.filter((b) => buckets[b.key] > 0);
  const total = shown.reduce((sum, b) => sum + buckets[b.key], 0);
  return (
    <div className="flex flex-col gap-4">
      <div aria-hidden className="flex h-3 gap-0.5">
        {shown.map((b) => (
          <span className={cn("min-w-1 first:rounded-l-full last:rounded-r-full", b.fill)} key={b.key} style={{ flexGrow: buckets[b.key] }} title={`${b.label}: ${buckets[b.key]}`} />
        ))}
      </div>
      <ul className="flex flex-col gap-2 text-sm">
        {shown.map((b) => (
          <li className="flex items-center gap-2" key={b.key}>
            <span aria-hidden className={cn("size-2.5 shrink-0 rounded-sm", b.fill)} />
            <span className="flex-1 text-muted-foreground">{b.label}</span>
            <span className="tabular-nums text-foreground">{buckets[b.key]}</span>
            <span className="w-10 text-right text-xs tabular-nums text-muted-foreground">{Math.round((buckets[b.key] / total) * 100)}%</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
