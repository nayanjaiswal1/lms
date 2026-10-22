import type { ReactNode } from "react";

import { Reveal } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";

type SceneTone = "plain" | "ink" | "clay" | "sun" | "sky";

// ink is always dark (terminal tokens are theme-independent), so its text uses the
// terminal foreground pair instead of the theme's foreground.
const TONE: Record<SceneTone, { panel: string; body: string }> = {
  plain: { panel: "border border-border bg-linear-to-b from-card to-background text-foreground", body: "text-muted-foreground" },
  ink: { panel: "border border-border bg-fanout-ink text-terminal-foreground", body: "text-terminal-muted-foreground" },
  clay: { panel: "bg-fanout-clay-tint text-foreground", body: "text-foreground" },
  sun: { panel: "bg-fanout-sun-tint text-foreground", body: "text-foreground" },
  sky: { panel: "bg-fanout-sky-tint text-foreground", body: "text-foreground" },
};

interface LandingSceneProps {
  id: string;
  eyebrow: string;
  headline: string;
  body: string;
  tone: SceneTone;
  children: ReactNode;
}

// One idea per panel: a mono eyebrow, a very large headline, one sentence, one visual.
// Panels are inset rounded cards (Apple product-page rhythm) rather than full-bleed bands.
export function LandingScene({ id, eyebrow, headline, body, tone, children }: LandingSceneProps) {
  const { panel, body: bodyTone } = TONE[tone];
  return (
    <section aria-labelledby={`${id}-heading`} className="scroll-mt-16 px-4 py-3 sm:px-6" id={id}>
      <div className={cn("mx-auto max-w-6xl overflow-hidden rounded-3xl px-6 py-16 ring-1 ring-inset ring-foreground/5 sm:px-12 sm:py-24", panel)}>
        <Reveal className="mx-auto max-w-3xl text-center">
          <p className="font-mono text-xs font-medium uppercase tracking-widest opacity-70">{eyebrow}</p>
          <h2 className="section-display mt-4" id={`${id}-heading`}>
            {headline}
          </h2>
          <p className={cn("mx-auto mt-6 max-w-xl text-pretty text-lg sm:text-xl", bodyTone)}>{body}</p>
        </Reveal>
        <Reveal className="mx-auto mt-12 max-w-3xl" delay={0.1}>
          {children}
        </Reveal>
      </div>
    </section>
  );
}
