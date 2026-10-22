import { LoopMock } from "@/components/landing/landing-loop-mock";
import { Reveal, Stagger, StaggerItem } from "@/components/landing/landing-motion";

export interface LoopStep {
  label: string;
  description: string;
}

interface LandingLoopProps {
  eyebrow: string;
  title: string;
  body: string;
  steps: readonly LoopStep[];
}

// Phones: the SVG is hidden and the steps become a railed vertical list. sm+: SVG above a 4-column caption row.
export function LandingLoop({ eyebrow, title, body, steps }: LandingLoopProps) {
  return (
    <section aria-labelledby="how-heading" className="scroll-mt-16 px-4 py-16 sm:px-6 sm:py-28" id="how">
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <p className="font-mono text-xs font-medium uppercase tracking-widest text-muted-foreground">{eyebrow}</p>
          <h2 className="section-display mt-4" id="how-heading">
            {title}
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-pretty text-lg text-muted-foreground sm:text-xl">{body}</p>
        </Reveal>

        <div className="mx-auto mt-14 max-w-3xl">
          <LoopMock labels={steps.map((step) => step.label)} />
          <Stagger className="mt-2 sm:mt-6">
            <ol className="flex flex-col gap-6 border-l-2 border-border pl-6 sm:grid sm:grid-cols-4 sm:gap-4 sm:border-l-0 sm:pl-0">
              {steps.map(({ label, description }) => (
                <li className="relative sm:text-center" key={label}>
                  <StaggerItem>
                    <span
                      aria-hidden
                      className="absolute -left-7.5 top-1.5 h-3 w-3 rounded-full bg-fanout-sun sm:hidden"
                    />
                    <h3 className="text-xl font-semibold tracking-tight">{label}</h3>
                    <p className="mt-1 text-pretty text-base text-muted-foreground">{description}</p>
                  </StaggerItem>
                </li>
              ))}
            </ol>
          </Stagger>
        </div>
      </div>
    </section>
  );
}
