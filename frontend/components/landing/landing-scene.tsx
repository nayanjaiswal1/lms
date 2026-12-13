import type { ReactNode } from "react";
import Link from "next/link";
import { ArrowRight, Check } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Reveal } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";

export type SceneTone = "light" | "ink";

const TONE: Record<SceneTone, { panel: string; text: string; body: string; eyebrow: string; chip: string; caption: string }> = {
  light: {
    panel: "border border-border bg-card",
    text: "text-foreground",
    body: "text-muted-foreground",
    eyebrow: "text-primary",
    chip: "bg-primary/10 text-primary",
    caption: "text-muted-foreground",
  },
  ink: {
    panel: "bg-fanout-ink",
    text: "dark text-foreground",
    body: "text-muted-foreground",
    eyebrow: "text-primary",
    chip: "bg-primary/15 text-primary",
    caption: "text-terminal-muted-foreground",
  },
};

interface LandingSceneProps {
  id: string;
  eyebrow: string;
  headline: string;
  body: string;
  bullets: readonly string[];
  link?: { label: string; href: string };
  plan?: string;
  tone: SceneTone;
  ai?: boolean;
  reverse?: boolean;
  children: ReactNode;
}

export function LandingScene({ id, eyebrow, headline, body, bullets, link, plan, tone, ai, reverse, children }: LandingSceneProps) {
  const t = TONE[tone];
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-2 sm:px-6" id={id}>
      <div className={cn("mx-auto grid max-w-6xl items-center gap-6 overflow-hidden rounded-2xl px-5 py-7 sm:px-8 sm:py-9 lg:grid-cols-2 lg:gap-10", t.panel)}>
        <Reveal className={cn("min-w-0", t.text)}>
          <div className="flex flex-wrap items-center gap-2">
            <p className={cn("text-xs font-bold uppercase tracking-widest", ai ? "text-ai" : t.eyebrow)}>{eyebrow}</p>
            {plan && <Badge variant="outline">{plan}</Badge>}
          </div>
          <h2 className="mt-3 text-balance text-xl font-extrabold leading-tight tracking-tight sm:text-3xl" id={`${id}-heading`}>
            {headline}
          </h2>
          <p className={cn("mt-3 text-pretty text-sm sm:text-base", t.body)}>{body}</p>
          <ul className="mt-4 flex flex-col gap-2">
            {bullets.map((bullet) => (
              <li className="flex items-start gap-3 text-sm font-medium" key={bullet}>
                <span className={cn("mt-0.5 inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full", ai ? "bg-ai/10 text-ai" : t.chip)}>
                  <Check aria-hidden className="h-3.5 w-3.5" />
                </span>
                {bullet}
              </li>
            ))}
          </ul>
          {link && (
            <Link className="mt-5 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" href={link.href}>
              {link.label} <ArrowRight aria-hidden className="h-3.5 w-3.5" />
            </Link>
          )}
        </Reveal>
        <Reveal className={cn("min-w-0", reverse && "lg:order-first")} delay={0.1}>
          {children}
          <p className={cn("mt-3 text-center text-xs", t.caption)}>Sample data</p>
        </Reveal>
      </div>
    </section>
  );
}
