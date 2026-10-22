import type { LucideIcon } from "lucide-react";

import { Reveal, Stagger, StaggerItem } from "@/components/landing/landing-motion";

export interface LoopStep {
  icon: LucideIcon;
  label: string;
  description: string;
}

interface LandingLoopProps {
  eyebrow: string;
  title: string;
  body: string;
  steps: readonly LoopStep[];
}

// Numbered steps: big number, solid brand icon chip, short title and sentence.
export function LandingLoop({ eyebrow, title, body, steps }: LandingLoopProps) {
  return (
    <section aria-labelledby="how-heading" className="scroll-mt-16 px-4 py-16 sm:px-6 sm:py-24" id="how">
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <p className="text-sm font-bold uppercase tracking-widest text-primary">{eyebrow}</p>
          <h2 className="mt-3 text-balance text-3xl font-extrabold tracking-tight sm:text-5xl" id="how-heading">
            {title}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-pretty text-lg text-muted-foreground">{body}</p>
        </Reveal>

        <Stagger className="mt-12">
          <ol className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            {steps.map(({ icon: Icon, label, description }, index) => (
              <li key={label}>
                <StaggerItem className="h-full rounded-3xl border border-border bg-card p-7">
                  <div className="flex items-center justify-between">
                    <span className="text-5xl font-extrabold tabular-nums leading-none text-primary">{String(index + 1).padStart(2, "0")}</span>
                    <span className="inline-flex h-12 w-12 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
                      <Icon aria-hidden className="h-6 w-6" />
                    </span>
                  </div>
                  <h3 className="mt-6 text-xl font-bold tracking-tight">{label}</h3>
                  <p className="mt-2 text-pretty text-muted-foreground">{description}</p>
                </StaggerItem>
              </li>
            ))}
          </ol>
        </Stagger>
      </div>
    </section>
  );
}
