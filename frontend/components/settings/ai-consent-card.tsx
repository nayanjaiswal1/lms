"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import { setAiConsentAction } from "@/app/(app)/settings/privacy/actions";
import { useI18n } from "@/lib/i18n/context";

interface AiConsentCardProps {
  initialConsent: boolean;
}

export function AiConsentCard({ initialConsent }: AiConsentCardProps) {
  const { t, text } = useI18n();
  const [consent, setConsent] = useState(initialConsent);
  const [pending, startTransition] = useTransition();

  function handleChange(next: boolean) {
    startTransition(async () => {
      const result = await setAiConsentAction(next);
      if (result.error) {
        toast.error(text(result.error));
        return;
      }
      setConsent(next);
    });
  }

  return (
    <section aria-labelledby="ai-consent-heading" className="card-base p-6 space-y-4">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="ai-consent-heading">
          {t("AI processing")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("Allow MindForge to send your diary text and uploaded captures (screenshots, PDFs, links) to our AI providers to detect habits and tasks, fix grammar and structure notes. Without this, those features stay off. You can withdraw at any time.")}
        </p>
      </div>
      <label className="flex items-center gap-3 text-sm text-foreground">
        <Switch checked={consent} disabled={pending} onCheckedChange={handleChange} />
        {consent ? t("AI processing is on") : t("AI processing is off")}
      </label>
    </section>
  );
}
