import { Reveal } from "@/components/landing/landing-motion";

interface Stat {
  value: string;
  label: string;
}

interface LandingStatsProps {
  stats: Stat[];
}

export function LandingStats({ stats }: LandingStatsProps) {
  return (
    <section aria-label="What you get" className="px-4 py-10 sm:px-6">
      <Reveal className="mx-auto grid max-w-6xl grid-cols-2 gap-px overflow-hidden rounded-3xl border border-border bg-border ring-1 ring-inset ring-foreground/5 lg:grid-cols-4">
        {stats.map(({ value, label }) => (
          <div className="flex flex-col items-center gap-2 bg-linear-to-b from-card to-background px-4 py-8 text-center" key={label}>
            <span className="bg-linear-to-b from-foreground to-muted-foreground bg-clip-text pb-1 text-5xl font-semibold tabular-nums leading-none tracking-tight text-transparent sm:text-6xl">{value}</span>
            <span className="text-sm text-muted-foreground">{label}</span>
          </div>
        ))}
      </Reveal>
    </section>
  );
}
