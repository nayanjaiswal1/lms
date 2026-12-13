import type { ReactNode } from "react";
import Link from "next/link";
import type { LucideIcon } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Reveal } from "@/components/landing/landing-motion";

export interface FeatureShowcaseItem {
  icon: LucideIcon;
  label: string;
  description: string;
  href?: string;
  plan?: string;
}

interface LandingFeaturesProps {
  title: string;
  subtitle: string;
  items: FeatureShowcaseItem[];
  id?: string;
  visual?: ReactNode;
}

export function LandingFeatures({ title, subtitle, items, id = "features", visual }: LandingFeaturesProps) {
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-10 sm:px-6 sm:py-12" id={id}>
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <h2 className="text-balance text-2xl font-extrabold tracking-tight sm:text-3xl" id={`${id}-heading`}>
            {title}
          </h2>
          <p className="mx-auto mt-3 max-w-xl text-pretty text-base text-muted-foreground">{subtitle}</p>
        </Reveal>

        {visual && <div className="mt-8">{visual}</div>}

        <ul className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map(({ icon: Icon, label, description, href, plan }, index) => (
            <li key={label}>
              <Reveal className="h-full" delay={(index % 3) * 0.06}>
                <div className="relative flex h-full flex-col gap-2 rounded-xl border border-border bg-card p-5 transition-colors duration-normal ease-smooth hover:bg-accent">
                  <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
                    <Icon aria-hidden className="h-5 w-5" />
                  </span>
                  <h3 className="text-lg font-bold tracking-tight">
                    {href ? (
                      <Link className="after:absolute after:inset-0 focus-visible:outline-none focus-visible:after:ring-2 focus-visible:after:ring-ring" href={href}>
                        {label}
                      </Link>
                    ) : (
                      label
                    )}
                  </h3>
                  <p className="text-pretty text-muted-foreground">{description}</p>
                  {plan && (
                    <Badge className="mt-auto w-fit" variant="outline">
                      {plan}
                    </Badge>
                  )}
                </div>
              </Reveal>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
