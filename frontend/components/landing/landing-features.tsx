import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

import { Reveal } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";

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

const ICON_TINTS = [
  "bg-fanout-clay-tint",
  "bg-fanout-olive-tint",
  "bg-fanout-sun-tint",
  "bg-fanout-sky-tint",
] as const;

// Bento rhythm: every 6 tiles fill two rows of a 4-col grid (2+1+1, then 1+1+2).
const WIDE_TILES = new Set([0, 5]);

export function LandingFeatures({ title, subtitle, items, id = "features", visual }: LandingFeaturesProps) {
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-16 sm:px-6 sm:py-28" id={id}>
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <h2 className="section-display" id={`${id}-heading`}>
            {title}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-pretty text-lg text-muted-foreground">{subtitle}</p>
        </Reveal>

        {visual && <div className="mt-14">{visual}</div>}

        <ul className="mt-14 grid grid-flow-dense gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {items.map(({ icon: Icon, label, description }, index) => {
            const wide = WIDE_TILES.has(index % 6);
            return (
              <li className={cn(wide && "lg:col-span-2")} key={label}>
                <Reveal className="h-full" delay={(index % 4) * 0.06}>
                  <div
                    className={cn(
                      "group flex h-full flex-col rounded-3xl border border-border bg-card p-7 transition-colors duration-normal ease-smooth hover:bg-accent",
                      wide ? "sm:min-h-64" : "sm:min-h-56",
                    )}
                  >
                    <span
                      className={cn(
                        ICON_TINTS[index % ICON_TINTS.length],
                        "inline-flex h-12 w-12 items-center justify-center rounded-xl text-foreground transition-transform duration-normal ease-smooth group-hover:scale-110",
                      )}
                    >
                      <Icon aria-hidden className="h-6 w-6" />
                    </span>
                    <h3 className={cn("mt-auto pt-8 font-semibold tracking-tight", wide ? "text-3xl" : "text-xl")}>{label}</h3>
                    <p className="mt-2 text-pretty text-muted-foreground">{description}</p>
                  </div>
                </Reveal>
              </li>
            );
          })}
        </ul>
      </div>
    </section>
  );
}
