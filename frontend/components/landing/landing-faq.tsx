import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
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
    <section
      aria-labelledby="faq-heading"
      className="scroll-mt-16 py-16 sm:py-28"
      id="faq"
    >
      <div className="page-container-sm">
        <Reveal>
          <h2 className="section-display text-center" id="faq-heading">
            {title}
          </h2>
        </Reveal>

        <Reveal className="mt-8" delay={0.08}>
          <Accordion collapsible type="single">
            {faqs.map(({ question, answer }) => (
              <AccordionItem key={question} value={question}>
                <AccordionTrigger className="py-4 text-base normal-case tracking-normal text-foreground">
                  {question}
                </AccordionTrigger>
                <AccordionContent className="text-muted-foreground">{answer}</AccordionContent>
              </AccordionItem>
            ))}
          </Accordion>
        </Reveal>
      </div>
    </section>
  );
}
