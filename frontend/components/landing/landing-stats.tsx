import { Reveal } from "@/components/landing/landing-motion";

export interface Stat {
  value: string;
  unit?: string;
  label: string;
}

interface LandingStatsProps {
  stats: readonly Stat[];
}

export function LandingStats({ stats }: LandingStatsProps) {
  return (
    <section aria-label="What you get" className="px-4 py-10 sm:px-6">
      <Reveal className="mx-auto grid max-w-6xl grid-cols-2 gap-px overflow-hidden rounded-3xl border border-border bg-border lg:grid-cols-4">
        {stats.map(({ value, unit, label }) => (
          <div className="flex flex-col items-center gap-2 bg-card px-4 py-8 text-center" key={label}>
            <p className="flex items-baseline gap-2">
              <span className="text-5xl font-extrabold tabular-nums leading-none tracking-tight text-primary sm:text-6xl">{value}</span>
              {unit && <span className="text-sm font-bold text-foreground">{unit}</span>}
            </p>
            <span className="text-sm text-muted-foreground">{label}</span>
          </div>
        ))}
      </Reveal>
    </section>
  );
}
