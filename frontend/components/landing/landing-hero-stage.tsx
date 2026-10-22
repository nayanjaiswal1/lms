import type { ReactNode } from "react";
import Image from "next/image";
import Link from "next/link";
import { ArrowRight, CircleCheck } from "lucide-react";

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
  chip: string;
  stage: ReactNode;
}

// Brand-tinted hero: pill link, bold H1 with the last sentence in the brand colour, two CTAs,
// one trust line, then the product mock overlapped by a small static chip.
// H1 and body carry no entrance animation so the LCP text paints immediately.
export function LandingHeroStage({
  eyebrow,
  eyebrowHref,
  heading,
  description,
  primaryCta,
  secondaryCta,
  footline,
  chip,
  stage,
}: LandingHeroStageProps) {
  const sentences = heading.split(/(?<=\.)\s+/);
  return (
    <section aria-labelledby="hero-heading" className="relative overflow-hidden bg-primary/5 pt-16 sm:pt-24">
      <div aria-hidden className={`absolute inset-0 ${styles.dotGrid}`} />
      <div aria-hidden className="absolute -top-24 left-1/4 h-96 w-96 rounded-full bg-primary/10 blur-3xl" />

      <div className="page-container relative">
        <div className="mx-auto max-w-4xl text-center">
          <Reveal>
            <Link
              className="inline-flex items-center gap-1.5 rounded-full border border-primary/30 bg-card px-4 py-1.5 text-sm font-semibold text-primary transition-colors duration-fast hover:bg-primary/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              href={eyebrowHref}
            >
              {eyebrow}
              <ArrowRight aria-hidden className="h-3.5 w-3.5" />
            </Link>
          </Reveal>
          <h1 className="mt-6 text-balance text-5xl font-extrabold leading-tight tracking-tight sm:text-7xl" id="hero-heading">
            {sentences.map((sentence, index) => (
              <span className={`mr-3 inline-block last:mr-0 sm:mr-5 ${index === sentences.length - 1 ? "text-primary" : ""}`} key={sentence}>
                {sentence}
              </span>
            ))}
          </h1>
          <p className="mx-auto mt-6 max-w-2xl text-pretty text-lg text-muted-foreground sm:text-xl">{description}</p>
          <Reveal delay={0.1}>
            <LandingCtaButtons className="mt-8 sm:justify-center" primaryCta={primaryCta} secondaryCta={secondaryCta} />
          </Reveal>
          <Reveal delay={0.15}>
            <p className="mt-5 text-sm text-muted-foreground">{footline}</p>
          </Reveal>
        </div>

        <div className="relative mx-auto mt-14 max-w-5xl pb-14 sm:mt-16 sm:pb-20">
          <div className="relative overflow-hidden rounded-3xl p-4 sm:p-10">
            <Image alt="" aria-hidden className="object-cover" fill priority sizes="(min-width: 1024px) 1024px, 100vw" src="/landing/orbs-hero.webp" />
            <div aria-hidden className="absolute inset-0 bg-background/60" />
            <div className="relative">
              <LandingStage>{stage}</LandingStage>
            </div>
          </div>
          <div className="absolute -bottom-2 right-2 flex items-center gap-2 rounded-xl border border-border bg-card px-4 py-3 text-sm font-semibold shadow-lg sm:bottom-8 sm:-right-4">
            <CircleCheck aria-hidden className="h-5 w-5 text-success" />
            {chip}
          </div>
          <p className="mt-4 text-center text-xs text-muted-foreground">Sample data</p>
        </div>
      </div>
    </section>
  );
}
