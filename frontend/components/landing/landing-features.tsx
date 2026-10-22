import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

import { Reveal } from "@/components/landing/landing-motion";

export interface FeatureShowcaseItem {
  icon: LucideIcon;
  label: string;
  description: string;
}

interface LandingFeaturesProps {
  title: string;
  subtitle: string;
  items: FeatureShowcaseItem[];
  id?: string;
  visual?: ReactNode;
}

// Bento of small cards: tinted icon chip, title, one line.
export function LandingFeatures({ title, subtitle, items, id = "features", visual }: LandingFeaturesProps) {
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-16 sm:px-6 sm:py-24" id={id}>
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <h2 className="text-balance text-3xl font-extrabold tracking-tight sm:text-5xl" id={`${id}-heading`}>
            {title}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-pretty text-lg text-muted-foreground">{subtitle}</p>
        </Reveal>

        {visual && <div className="mt-12">{visual}</div>}

        <ul className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map(({ icon: Icon, label, description }, index) => (
            <li key={label}>
              <Reveal className="h-full" delay={(index % 3) * 0.06}>
                <div className="flex h-full flex-col gap-3 rounded-2xl border border-border bg-card p-6 transition-colors duration-normal ease-smooth hover:bg-accent">
                  <span className="inline-flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
                    <Icon aria-hidden className="h-5 w-5" />
                  </span>
                  <h3 className="text-lg font-bold tracking-tight">{label}</h3>
                  <p className="text-pretty text-muted-foreground">{description}</p>
                </div>
              </Reveal>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
