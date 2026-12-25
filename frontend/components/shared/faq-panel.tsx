"use client";

import { HelpCircle } from "lucide-react";
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from "@nayanjaiswal1/kit/ui/accordion";
import type { CourseFAQ } from "@/lib/server/messaging";
import { useI18n } from "@/lib/i18n/context";

interface FAQPanelProps {
  faqs: CourseFAQ[];
}

export function FAQPanel({ faqs }: FAQPanelProps) {
  const { t } = useI18n();
  if (faqs.length === 0) {
    return (
      <div className="empty-state py-10">
        <HelpCircle aria-hidden className="h-8 w-8 text-muted-foreground" />
        <p className="mt-2 text-sm text-muted-foreground">{t("No FAQs yet for this course.")}</p>
      </div>
    );
  }

  return (
    <section aria-label={t("Frequently asked questions")} className="mt-8">
      <h2 className="section-title mb-4">{t("Frequently asked questions")}</h2>
      <Accordion className="card-base divide-y divide-border overflow-hidden p-0" collapsible type="single">
        {faqs.map((faq) => (
          <AccordionItem className="border-b-0" key={faq.id} value={faq.id}>
            <AccordionTrigger className="gap-4 px-5 py-4 text-sm font-medium normal-case tracking-normal text-foreground">
              <span className="flex min-w-0 flex-1 items-start gap-2">
                {faq.ai_generated && <span className="ai-badge mt-0.5 shrink-0">AI</span>}
                <span>{faq.question}</span>
              </span>
            </AccordionTrigger>
            <AccordionContent className="px-5 pb-4 text-sm leading-relaxed text-muted-foreground">{faq.answer}</AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </section>
  );
}
