import Image from "next/image";

import { LandingCtaButtons } from "@/components/landing/landing-cta-buttons";
import { Reveal } from "@/components/landing/landing-motion";

interface Cta {
  label: string;
  href: string;
}

interface LandingCtaProps {
  heading: string;
  description: string;
  primaryCta: Cta;
  secondaryCta?: Cta;
}

export function LandingCta({ heading, description, primaryCta, secondaryCta }: LandingCtaProps) {
  return (
    <section aria-labelledby="cta-heading" className="px-4 py-10 sm:px-6 sm:py-12">
      <div className="dark relative mx-auto max-w-6xl overflow-hidden rounded-2xl bg-fanout-ink px-6 py-10 text-foreground sm:px-10">
                <Image alt="" aria-hidden className="object-cover" fill loading="lazy" sizes="(min-width: 1152px) 1152px, 100vw" src="/landing/orbs-cta.webp" />
        <div aria-hidden className="absolute inset-0 bg-fanout-ink/75" />
        <Reveal className="relative flex flex-col items-start gap-6 lg:flex-row lg:items-center lg:justify-between">
          <div className="max-w-xl">
            <h2 className="text-balance text-2xl font-extrabold tracking-tight sm:text-3xl" id="cta-heading">
              {heading}
            </h2>
            <p className="mt-2 text-base text-muted-foreground">{description}</p>
          </div>
          <LandingCtaButtons primaryCta={primaryCta} secondaryCta={secondaryCta} />
        </Reveal>
      </div>
    </section>
  );
}
