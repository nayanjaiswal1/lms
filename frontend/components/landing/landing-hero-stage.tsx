import type { ReactNode } from "react";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { LandingCtaButtons } from "@/components/landing/landing-cta-buttons";
import { Reveal } from "@/components/landing/landing-motion";
import { LandingStage } from "@/components/landing/landing-stage";
import styles from "./landing-hero.module.css";

interface HeroCta {
  label: string;
  href: string;
}

interface LandingHeroStageProps {
  eyebrow: string;
  eyebrowHref: string;
  heading: string;
  description: string;
  primaryCta: HeroCta;
  secondaryCta: HeroCta;
  footline: string;
  stage: ReactNode;
}

// Centered oversized headline over static colour glows, with the product mock rising beneath.
// H1 and body carry no entrance animation so the LCP text paints immediately.
export function LandingHeroStage({
  eyebrow,
  eyebrowHref,
  heading,
  description,
  primaryCta,
  secondaryCta,
  footline,
  stage,
}: LandingHeroStageProps) {
  return (
    <section aria-labelledby="hero-heading" className="relative overflow-hidden pt-20 sm:pt-32">
      <div aria-hidden className={`absolute inset-0 ${styles.dotGrid}`} />
      <div aria-hidden className="absolute -top-24 left-1/4 h-96 w-96 rounded-full bg-fanout-sun-tint blur-3xl" />
      <div aria-hidden className="absolute -top-10 right-1/4 h-80 w-80 rounded-full bg-fanout-sky-tint blur-3xl" />

      <div className="page-container relative">
        <div className="mx-auto max-w-4xl text-center">
          <Reveal>
            <Link
              className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card/70 px-4 py-1.5 text-sm font-medium backdrop-blur transition-colors duration-fast hover:bg-card focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              href={eyebrowHref}
            >
              {eyebrow}
              <ArrowRight aria-hidden className="h-3.5 w-3.5" />
            </Link>
          </Reveal>
          <h1
            className="mt-6 text-balance bg-linear-to-b from-foreground to-muted-foreground bg-clip-text pb-2 text-5xl font-semibold leading-none tracking-tight text-transparent sm:text-7xl lg:text-8xl"
            id="hero-heading"
          >
            {heading.split(/(?<=\.)\s+/).map((sentence) => (
              <span className="mr-3 inline-block last:mr-0 sm:mr-5" key={sentence}>
                {sentence}
              </span>
            ))}
          </h1>
          <p className="mx-auto mt-6 max-w-2xl text-pretty text-lg text-muted-foreground sm:text-2xl">{description}</p>
          <Reveal delay={0.1}>
            <LandingCtaButtons className="mt-10 sm:justify-center" primaryCta={primaryCta} secondaryCta={secondaryCta} />
          </Reveal>
          <Reveal delay={0.15}>
            <p className="mt-5 text-sm text-muted-foreground">{footline}</p>
          </Reveal>
        </div>

        <div className="relative mx-auto mt-16 max-w-4xl pb-12 sm:mt-20 sm:pb-16">
          <LandingStage>
            {stage}
          </LandingStage>
        </div>
      </div>
    </section>
  );
}
