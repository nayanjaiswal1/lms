"use client";

import { useActionState, useState } from "react";
import { Sparkles, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { isSuggestion, nextSuggestion } from "@/lib/courses/review-suggestions";
import { submitReviewAction } from "@/lib/courses/actions";
import type { ActionResult } from "@/lib/server/api";
import { cn } from "@/lib/utils";

interface ReviewFormProps {
  courseId: string;
  initialRating: number | null;
  /** The review text saved earlier. */
  initialComment?: string;
  /** The learner has finished every lesson; shapes the suggested sentences. */
  courseComplete?: boolean;
  onSubmitted?: (rating: number) => Promise<void> | void;
  className?: string;
}

export function ReviewForm({ courseId, initialRating, initialComment = "", courseComplete = false, onSubmitted, className }: ReviewFormProps) {
  const [rating, setRating] = useState(initialRating ?? 0);
  const [comment, setComment] = useState(initialComment);

  // a star choice puts a fitting sentence in the box, unless the learner has written their own
  function pick(n: number) {
    setRating(n);
    setComment((current) => (!current.trim() || isSuggestion(current) ? nextSuggestion(n, courseComplete, "") : current));
  }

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
    <form action={action} className={cn("flex flex-col gap-3 border-t border-border pt-6", className)}>
      <input name="course_id" type="hidden" value={courseId} />
      <input name="rating" type="hidden" value={rating} />

      <p className="text-sm font-medium">{initialRating ? "Your review" : "Review this course"}</p>

      <div aria-label="Star rating" className="flex items-center gap-1" role="radiogroup">
        {[1, 2, 3, 4, 5].map((n) => (
          <Button aria-label={`${n} star${n === 1 ? "" : "s"}`}
            aria-pressed={rating >= n}
            className="touch-target text-primary"
            key={n}
            type="button"
            variant="unstyled"
            onClick={() => pick(n)}
          >
            <Star aria-hidden className="h-5 w-5" fill={rating >= n ? "currentColor" : "none"} />
          </Button>
        ))}
      </div>

      {rating > 0 && (
        <div className="flex flex-col gap-1.5">
          <Textarea
            className="rounded-none"
            aria-label="Write a review (optional)"
            maxLength={2000}
            name="comment"
            placeholder="Share what worked or what didn't (optional)…"
            rows={3}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
          {(!comment.trim() || isSuggestion(comment)) && (
            <Button
              className="w-fit rounded-none text-muted-foreground"
              size="sm"
              type="button"
              variant="ghost"
              onClick={() => setComment(nextSuggestion(rating, courseComplete, comment))}
            >
              <Sparkles aria-hidden className="h-4 w-4" />
              Suggest another
            </Button>
          )}
        </div>
      )}

      {state.error && (
        <p className="text-sm text-destructive" role="alert">{state.error}</p>
      )}

      <Button className="w-fit rounded-none" disabled={isPending || rating === 0} size="sm" type="submit">
        {isPending ? "Saving…" : initialRating ? "Update review" : "Submit review"}
      </Button>
    </form>
  );
}
