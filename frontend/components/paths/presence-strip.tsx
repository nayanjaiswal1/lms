import { formatCount } from "@/lib/paths/format-count";
import type { PresenceStats } from "@/lib/server/presence";

const BUCKET_LABELS = ["up to 24%", "25–49%", "50–74%", "75–99%", "done"];

/** Four community numbers for a public path, or one line while too few people are learning it. */
export function PresenceStrip({ stats, questions }: { stats: PresenceStats | null; questions: number }) {
  if (!stats) return null;
  if (!stats.visible) {
    return <p className="text-sm text-muted-foreground">Be one of the first to learn this path · {formatCount(questions)} questions</p>;
  }
  const tiles = [
    { value: formatCount(stats.learners), label: "learners" },
    { value: formatCount(stats.active_7d), label: "active (7d)" },
    { value: formatCount(questions), label: "questions" },
    { value: `${stats.median_progress}%`, label: "median done" },
  ];
  const total = Math.max(stats.learners, 1);
  return (
    <section aria-label="Community" className="flex flex-col gap-2">
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {tiles.map((t) => (
          <div className="card-base p-4" key={t.label}>
            <dd className="text-2xl font-semibold tabular-nums">{t.value}</dd>
            <dt className="text-sm text-muted-foreground">{t.label}</dt>
          </div>
        ))}
      </dl>
      <p className="text-xs text-muted-foreground">~{formatCount(stats.visitors_month)} visitors this month</p>
      <details className="text-sm">
        <summary className="cursor-pointer font-medium">How others are doing</summary>
        <ul className="mt-2 flex flex-col gap-1">
          {BUCKET_LABELS.map((label, i) => (
            <li className="flex items-center gap-3" key={label}>
              <span className="w-20 shrink-0 text-muted-foreground">{label}</span>
              <span aria-hidden className="progress-track h-2 flex-1">
                <span className="progress-fill block" style={{ "--progress": `${Math.round(((stats.buckets[i] ?? 0) / total) * 100)}%` } as React.CSSProperties} />
              </span>
              <span className="w-10 text-right tabular-nums">{stats.buckets[i] ?? 0}</span>
            </li>
          ))}
        </ul>
      </details>
    </section>
  );
}
