import type { ReactNode } from "react";
import { Check } from "lucide-react";

import { Reveal } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";

export type SceneTone = "light" | "ink" | "brand";

// ink is always dark: its text column re-points the tokens with the `dark` class, so
// text-foreground / text-primary / text-ai resolve to their dark-theme values on the dark panel.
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
  brand: {
    panel: "bg-primary",
    text: "text-primary-foreground",
    body: "text-primary-foreground",
    eyebrow: "text-primary-foreground",
    chip: "bg-primary-foreground/20 text-primary-foreground",
    caption: "text-primary-foreground",
  },
};

interface LandingSceneProps {
  id: string;
  eyebrow: string;
  headline: string;
  body: string;
  bullets: readonly string[];
  tone: SceneTone;
  // AI content uses the cyan accent instead of amber (never on the brand panel).
  ai?: boolean;
  // Visual on the left, text on the right (from lg up). Phones always stack the visual under the text.
  reverse?: boolean;
  children: ReactNode;
}

export function LandingScene({ id, eyebrow, headline, body, bullets, tone, ai, reverse, children }: LandingSceneProps) {
  const t = TONE[tone];
  const accent = ai && tone !== "brand";
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-3 sm:px-6" id={id}>
      <div className={cn("mx-auto grid max-w-6xl items-center gap-10 overflow-hidden rounded-3xl px-6 py-12 sm:px-12 sm:py-16 lg:grid-cols-2 lg:gap-16", t.panel)}>
        <Reveal className={cn("min-w-0", t.text)}>
          <p className={cn("text-sm font-bold uppercase tracking-widest", accent ? "text-ai" : t.eyebrow)}>{eyebrow}</p>
          <h2 className="mt-3 text-balance text-3xl font-extrabold leading-tight tracking-tight sm:text-5xl" id={`${id}-heading`}>
            {headline}
          </h2>
          <p className={cn("mt-5 text-pretty text-lg", t.body)}>{body}</p>
          <ul className="mt-6 flex flex-col gap-3">
            {bullets.map((bullet) => (
              <li className="flex items-start gap-3 font-medium" key={bullet}>
                <span className={cn("mt-0.5 inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full", accent ? "bg-ai/10 text-ai" : t.chip)}>
                  <Check aria-hidden className="h-3.5 w-3.5" />
                </span>
                {bullet}
              </li>
            ))}
          </ul>
        </Reveal>
        <Reveal className={cn("min-w-0", reverse && "lg:order-first")} delay={0.1}>
          {children}
          <p className={cn("mt-3 text-center text-xs", t.caption)}>Sample data</p>
        </Reveal>
      </div>
    </section>
  );
}
