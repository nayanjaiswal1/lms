import type { Sample } from "@/lib/algo-visualizer/samples";

interface AlgorithmInfoProps {
  sample: Sample;
}

export function AlgorithmInfo({ sample }: AlgorithmInfoProps) {
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-lg border border-border bg-card px-4 py-2.5 text-sm">
      <span className="rounded-pill border border-primary/20 bg-primary/10 px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wide text-primary">
        {sample.tag}
      </span>
      <p className="min-w-0 flex-1 basis-60 text-muted-foreground">{sample.description}</p>
      <span className="font-mono text-xs text-foreground">
        <span className="text-muted-foreground">Time</span> {sample.timeComplexity}
      </span>
      <span className="font-mono text-xs text-foreground">
        <span className="text-muted-foreground">Space</span> {sample.spaceComplexity}
      </span>
    </div>
  );
}
