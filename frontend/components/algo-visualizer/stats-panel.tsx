interface StatsPanelProps {
  step: number;
  total: number;
  linesRun: number;
  printed: number;
}

export function StatsPanel({ step, total, linesRun, printed }: StatsPanelProps) {
  const rows = [
    ["Step", `${step} / ${total}`],
    ["Lines run", String(linesRun)],
    ["Printed", String(printed)],
  ];
  return (
    <div className="card-base h-full overflow-auto">
      <p className="section-title mb-2">Stats</p>
      <dl className="flex flex-col gap-1.5 text-sm">
        {rows.map(([label, value]) => (
          <div className="flex-between" key={label}>
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="font-mono font-medium text-foreground">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
