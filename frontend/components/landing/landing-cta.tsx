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
    <section aria-labelledby="cta-heading" className="px-4 py-16 sm:px-6 sm:py-24">
      <div className="relative mx-auto max-w-6xl overflow-hidden rounded-3xl bg-fanout-ink px-6 py-24 text-center sm:py-32">
        <div aria-hidden className="absolute -left-20 -top-20 h-80 w-80 rounded-full bg-fanout-sun-tint blur-3xl" />
        <div aria-hidden className="absolute -bottom-24 -right-16 h-80 w-80 rounded-full bg-fanout-sky-tint blur-3xl" />
        <Reveal className="relative">
          <h2
            className="section-display mx-auto max-w-3xl text-terminal-foreground"
            id="cta-heading"
          >
            {heading}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-lg text-terminal-muted-foreground">{description}</p>
          <LandingCtaButtons className="mt-10 sm:justify-center" primaryCta={primaryCta} secondaryCta={secondaryCta} />
        </Reveal>
      </div>
    </section>
  );
}
