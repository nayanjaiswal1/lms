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
    <section aria-label="What you get" className="px-4 py-12 sm:px-6 sm:py-16">
      <Reveal className="mx-auto grid max-w-6xl grid-cols-2 gap-x-6 gap-y-10 lg:grid-cols-4">
        {stats.map(({ value, unit, label }) => (
          <div className="border-l-4 border-primary pl-4 sm:pl-5" key={label}>
            <p className="flex flex-wrap items-baseline gap-x-2">
              <span className="text-5xl font-extrabold tabular-nums leading-none tracking-tight text-foreground sm:text-6xl">{value}</span>
              {unit && <span className="text-base font-bold text-primary sm:text-lg">{unit}</span>}
            </p>
            <p className="mt-3 text-sm text-muted-foreground sm:text-base">{label}</p>
          </div>
        ))}
      </Reveal>
    </section>
  );
}
