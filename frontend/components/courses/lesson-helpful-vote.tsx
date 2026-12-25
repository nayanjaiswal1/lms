"use client";

import { useActionState, useState } from "react";
import { ThumbsDown, ThumbsUp } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { submitLessonHelpfulAction } from "@/lib/feedback/actions";
import type { ActionResult } from "@/lib/server/api";
import { useI18n } from "@/lib/i18n/context";

interface LessonHelpfulVoteProps {
  moduleId: string;
  initialHelpful: boolean | null;
  initialComment: string;
}

export function LessonHelpfulVote({ moduleId, initialHelpful, initialComment }: LessonHelpfulVoteProps) {
  const { t, text } = useI18n();
  const [helpful, setHelpful] = useState<boolean | null>(initialHelpful);
  const [saved, setSaved] = useState<boolean | null>(initialHelpful);

  async function submit(_prev: ActionResult, formData: FormData): Promise<ActionResult> {
    if (helpful === null) return {};
    const note = formData.get("comment");
    const result = await submitLessonHelpfulAction(moduleId, helpful, typeof note === "string" ? note : "");
    if (result.ok) setSaved(helpful);
    return result;
  }

  const [state, action, isPending] = useActionState<ActionResult, FormData>(submit, {});

  return (
    <form action={action} className="flex flex-col gap-3 border-t border-border pt-6">
      <div className="flex flex-wrap items-center gap-2">
        <p className="text-sm font-medium">{t("Was this lesson helpful?")}</p>
        <Button aria-label={t("Helpful")} aria-pressed={helpful === true} className="touch-target" size="sm" type="button" variant={helpful === true ? "default" : "outline"} onClick={() => setHelpful(true)}>
          <ThumbsUp aria-hidden className="h-4 w-4" />
        </Button>
        <Button aria-label={t("Not helpful")} aria-pressed={helpful === false} className="touch-target" size="sm" type="button" variant={helpful === false ? "default" : "outline"} onClick={() => setHelpful(false)}>
          <ThumbsDown aria-hidden className="h-4 w-4" />
        </Button>
      </div>
      {helpful === false && (
        <Textarea aria-label={t("What was missing? (optional)")} defaultValue={initialComment} maxLength={1000} name="comment" placeholder={t("What was missing or confusing? (optional)")} rows={2} />
      )}
      {state.error && <p className="text-sm text-destructive" role="alert">{text(state.error)}</p>}
      {helpful !== null && (
        <Button className="w-fit" disabled={isPending} size="sm" type="submit" variant="outline">
          {isPending ? t("Saving…") : saved === helpful && state.ok ? t("Saved") : t("Send feedback")}
        </Button>
      )}
    </form>
  );
}
