import { ProgressRing } from "@nayanjaiswal1/kit/ui/progress-ring";

interface ProgressMeterProps {
  done: number;
  total: number;
  medianProgress?: number | null;
}

export function ProgressMeter({ done, total, medianProgress = null }: ProgressMeterProps) {
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  return (
    <section aria-label="Your progress" className="flex shrink-0 items-center gap-3">
      <ProgressRing className="stroke-success" pct={pct} size={32} />
      <div className="flex flex-col">
        <span className="text-sm font-semibold leading-tight tabular-nums">
          {done}
          <span className="font-normal text-muted-foreground"> / {total} solved</span>
        </span>
        {medianProgress !== null && <span className="text-xs text-muted-foreground">Median learner {medianProgress}%</span>}
      </div>
    </section>
  );
}
