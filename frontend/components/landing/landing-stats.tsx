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
    <section aria-label="What you get" className="px-4 py-6 sm:px-6 sm:py-8">
      <Reveal className="mx-auto grid max-w-3xl grid-cols-2 gap-x-6 gap-y-6 lg:grid-cols-4">
        {stats.map(({ value, unit, label }) => (
          <div className="border-l-2 border-primary pl-3 sm:pl-4" key={label}>
            <p className="flex flex-wrap items-baseline gap-x-2">
              <span className="text-2xl font-extrabold tabular-nums leading-none tracking-tight text-foreground sm:text-3xl">{value}</span>
              {unit && <span className="text-xs font-bold text-primary sm:text-sm">{unit}</span>}
            </p>
            <p className="mt-1.5 text-xs text-muted-foreground">{label}</p>
          </div>
        ))}
      </Reveal>
    </section>
  );
}
