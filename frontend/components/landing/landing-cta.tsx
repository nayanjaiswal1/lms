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
      <div className="mx-auto max-w-6xl overflow-hidden rounded-3xl bg-primary px-6 py-20 text-center text-primary-foreground sm:py-28">
        <Reveal>
          <h2 className="mx-auto max-w-3xl text-balance text-4xl font-extrabold tracking-tight sm:text-6xl" id="cta-heading">
            {heading}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-lg">{description}</p>
          <LandingCtaButtons className="mt-10 sm:justify-center" onBrand primaryCta={primaryCta} secondaryCta={secondaryCta} />
        </Reveal>
      </div>
    </section>
  );
}
