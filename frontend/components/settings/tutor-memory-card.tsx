"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import {
  clearTutorMemoryAction,
  setTutorMemoryEnabledAction,
  type TutorMemory,
} from "@/app/(app)/settings/privacy/actions";
import { useI18n } from "@/lib/i18n/context";

interface TutorMemoryCardProps {
  memory: TutorMemory;
}

export function TutorMemoryCard({ memory }: TutorMemoryCardProps) {
  const { t, text } = useI18n();
  const [pending, startTransition] = useTransition();
  const empty = memory.summary === "" && memory.weak_topics.length === 0;

  function run(action: () => Promise<{ error?: string }>, done: string) {
    startTransition(async () => {
      const result = await action();
      if (result.error) toast.error(text(result.error));
      else toast.success(done);
    });
  }

  return (
    <section aria-labelledby="tutor-memory-heading" className="card-base p-6 space-y-4">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="tutor-memory-heading">
          {t("AI tutor memory")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("The AI tutor keeps a short note about what you found hard in earlier sessions, so it can pick up where you left off. It never stores full conversations, stays within this organisation, and turning it off deletes it.")}
        </p>
      </div>
      <label className="flex items-center gap-3 text-sm text-foreground">
        <Switch
          checked={memory.enabled}
          disabled={pending}
          onCheckedChange={(next) =>
            run(() => setTutorMemoryEnabledAction(next), next ? t("Tutor memory turned on") : t("Tutor memory turned off and deleted"))
          }
        />
        {memory.enabled ? t("Tutor memory is on") : t("Tutor memory is off")}
      </label>
      {memory.enabled && (
        <div className="ai-surface space-y-3 p-4">
          {empty ? (
            <p className="text-sm text-muted-foreground">{t("Nothing remembered yet.")}</p>
          ) : (
            <>
              {memory.summary && <p className="whitespace-pre-line text-sm">{memory.summary}</p>}
              {memory.weak_topics.length > 0 && (
                <ul aria-label={t("Topics you found hard")} className="flex flex-wrap gap-2">
                  {memory.weak_topics.map((topic) => (
                    <li className="ai-badge" key={topic}>{topic}</li>
                  ))}
                </ul>
              )}
            </>
          )}
          <Button disabled={pending || empty} onClick={() => run(clearTutorMemoryAction, t("Tutor memory cleared"))} size="sm" variant="outline">
            {t("Clear memory")}
          </Button>
        </div>
      )}
    </section>
  );
}
