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
    <section aria-labelledby="faq-heading" className="scroll-mt-16 py-10 sm:py-12" id="faq">
      <div className="page-container-sm">
        <Reveal>
          <h2 className="text-balance text-center text-2xl font-extrabold tracking-tight sm:text-3xl" id="faq-heading">
            {title}
          </h2>
        </Reveal>

        <Reveal className="mt-8 flex flex-col gap-3" delay={0.08}>
          {faqs.map(({ question, answer }) => (
            <details className="group rounded-xl border border-border bg-card px-5 py-3" key={question}>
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
