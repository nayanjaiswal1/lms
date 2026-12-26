"use client";

import { useActionState, useState } from "react";
import { Star } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { submitReviewAction } from "@/lib/courses/actions";
import type { ActionResult } from "@/lib/server/api";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

interface ReviewFormProps {
  courseId: string;
  initialRating: number | null;
  initialComment?: string;
  onSubmitted?: (rating: number) => Promise<void> | void;
  className?: string;
}

export function ReviewForm({ courseId, initialRating, initialComment = "", onSubmitted, className }: ReviewFormProps) {
  const { t, text, plural } = useI18n();
  const [rating, setRating] = useState(initialRating ?? 0);
  const [comment, setComment] = useState(initialComment);

  async function submit(_prev: ActionResult, formData: FormData): Promise<ActionResult> {
    const courseId = formData.get("course_id") as string;
    const rating = Number(formData.get("rating"));
    const note = formData.get("comment");
    const result = await submitReviewAction(courseId, rating, typeof note === "string" ? note : "");
    if (result.ok) await onSubmitted?.(rating);
    return result;
  }

  const [state, action, isPending] = useActionState<ActionResult, FormData>(submit, {});

  return (
    <form action={action} className={cn("flex flex-col gap-3 border-t border-border pt-6", className)} onReset={(e) => state.error && e.preventDefault()}>
      <input name="course_id" type="hidden" value={courseId} />
      <input name="rating" type="hidden" value={rating} />

      <p className="text-sm font-medium">{initialRating ? t("Your review") : t("Review this course")}</p>

      <div aria-label={t("Star rating")} className="flex items-center gap-1" role="radiogroup">
        {[1, 2, 3, 4, 5].map((n) => (
          <Button aria-label={plural({ one: "{count} star", other: "{count} stars" }, n)}
            aria-pressed={rating >= n}
            className="touch-target text-primary"
            key={n}
            type="button"
            variant="unstyled"
            onClick={() => setRating(n)}
          >
            <Star aria-hidden className="h-5 w-5" fill={rating >= n ? "currentColor" : "none"} />
          </Button>
        ))}
      </div>

      {rating > 0 && (
        <div className="flex flex-col gap-1.5">
          <Textarea
            aria-label={t("Write a review (optional)")}
            maxLength={2000}
            name="comment"
            placeholder={t("Share what worked or what didn't (optional)…")}
            rows={3}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
        </div>
      )}

      {state.error && (
        <p className="text-sm text-destructive" role="alert">{text(state.error)}</p>
      )}

      <Button className="w-fit self-end" disabled={isPending || rating === 0} size="sm" type="submit">
        {isPending ? t("Saving…") : initialRating ? t("Update review") : t("Submit review")}
      </Button>
    </form>
  );
}
