import { ProgressRing } from "@/components/shared/progress-ring";

interface ProgressMeterProps {
  done: number;
  total: number;
  /** Community median in percent, shown as a comparison line. */
  medianProgress?: number | null;
}

/** The path's progress as a small card: a ring with the percentage in it, and what that is made of. */
export function ProgressMeter({ done, total, medianProgress = null }: ProgressMeterProps) {
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  return (
    <section aria-label="Your progress" className="flex shrink-0 items-center gap-4 rounded-xl bg-muted/50 px-5 py-4">
      <div className="relative flex h-16 w-16 items-center justify-center">
        <ProgressRing className="stroke-success" pct={pct} size={64} />
        <span className="absolute text-sm font-semibold tabular-nums">{pct}%</span>
      </div>
      <div className="flex flex-col">
        <span className="text-lg font-semibold leading-tight tabular-nums">
          {done}
          <span className="text-sm font-normal text-muted-foreground"> / {total}</span>
        </span>
        <span className="text-xs text-muted-foreground">solved</span>
        {medianProgress !== null && (
          <span className="mt-1 text-xs text-muted-foreground">Median learner {medianProgress}%</span>
        )}
      </div>
    </section>
  );
}
