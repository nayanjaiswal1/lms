import type { RecapStat } from "@/lib/server/weekly-recap";

function change({ count, previous }: RecapStat, period: string) {
  if (previous === 0) return `none last ${period}`;
  const d = count - previous;
  return d === 0 ? `same as last ${period}` : `${d > 0 ? "+" : ""}${d} vs last ${period}`;
}

interface RecapStatsProps {
  stats: RecapStat[];
  period: "week" | "month";
}

export function RecapStats({ stats, period }: RecapStatsProps) {
  if (stats.length === 0) return null;
  return (
    <ul className="grid-stats">
      {stats.map((s) => (
        <li className="card-base flex flex-col gap-1 p-4" key={s.kind}>
          <span className="text-2xl font-semibold">{s.count}</span>
          <span className="text-sm">{s.label}</span>
          <span className="text-xs text-muted-foreground">{change(s, period)}</span>
        </li>
      ))}
    </ul>
  );
}
