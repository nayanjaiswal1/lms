import { ChevronDown } from "lucide-react";

import { Reveal } from "@/components/landing/landing-motion";

export interface FaqItem {
  question: string;
  answer: string;
}

interface LandingFaqProps {
  title: string;
  faqs: FaqItem[];
}

export function LandingFaq({ title, faqs }: LandingFaqProps) {
  return (
    <section aria-labelledby="faq-heading" className="scroll-mt-16 py-16 sm:py-24" id="faq">
      <div className="page-container-sm">
        <Reveal>
          <h2 className="text-balance text-center text-3xl font-extrabold tracking-tight sm:text-5xl" id="faq-heading">
            {title}
          </h2>
        </Reveal>

        <Reveal className="mt-10 flex flex-col gap-3" delay={0.08}>
          {faqs.map(({ question, answer }) => (
            <details className="group rounded-2xl border border-border bg-card px-6 py-4" key={question}>
              <summary className="flex cursor-pointer list-none items-center justify-between gap-4 font-bold focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden">
                {question}
                <ChevronDown aria-hidden className="h-5 w-5 shrink-0 text-primary transition-transform duration-normal group-open:rotate-180" />
              </summary>
              <p className="mt-3 text-pretty text-muted-foreground">{answer}</p>
            </details>
          ))}
        </Reveal>
      </div>
    </section>
  );
}
