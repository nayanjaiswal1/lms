import { LoopMock } from "@/components/landing/landing-loop-mock";
import { cn } from "@/lib/utils";
import { Float, Reveal, Stagger, StaggerItem } from "@/components/landing/landing-motion";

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

// Steps follow the loop clockwise from the top-left, so each caption sits beside its node on sm+.
const SLOT = [
  "sm:col-start-1 sm:row-start-1",
  "sm:col-start-2 sm:row-start-1",
  "sm:col-start-2 sm:row-start-3",
  "sm:col-start-1 sm:row-start-3",
] as const;

// Phones: the SVG is hidden and the steps become a railed vertical list. sm+: SVG above a 4-column caption row.
export function LandingLoop({ eyebrow, title, body, steps }: LandingLoopProps) {
  return (
    <section aria-labelledby="how-heading" className="scroll-mt-16 px-4 py-10 sm:px-6 sm:py-12" id="how">
      <div className="mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <p className="font-mono text-xs font-medium uppercase tracking-widest text-muted-foreground">{eyebrow}</p>
          <h2 className="mt-3 text-balance text-2xl font-extrabold tracking-tight sm:text-3xl" id="how-heading">
            {title}
          </h2>
          <p className="mx-auto mt-3 max-w-xl text-pretty text-base text-muted-foreground">{body}</p>
        </Reveal>

        <div className="mx-auto mt-10 max-w-3xl sm:grid sm:grid-cols-2 sm:gap-x-6">
          <LoopMock labels={steps.map((step) => step.label)} />
          <Stagger className="mt-2 sm:contents">
            <ol className="flex flex-col gap-6 border-l-2 border-border pl-6 sm:contents">
              {steps.map(({ label, description }, index) => (
                <li className={cn("relative sm:text-center", SLOT[index])} key={label}>
                  <StaggerItem>
                    <span
                      aria-hidden
                      className="absolute -left-7.5 top-1.5 h-3 w-3 rounded-full bg-fanout-sun sm:hidden"
                    />
                    <Float delay={index * 0.7}>
                      <h3 className="text-xl font-semibold tracking-tight">{label}</h3>
                      <p className="mt-1 text-pretty text-base text-muted-foreground">{description}</p>
                    </Float>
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
