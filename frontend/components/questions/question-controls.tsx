"use client";

import { useActionState, useOptimistic, useTransition } from "react";
import { Sparkles, Star } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { attemptAction, generateAnswerAction, updateQuestionAction } from "@/lib/questions/actions";
import { type Attempt, HIT_SCORE, formText } from "@/lib/questions/types";
import { cn } from "@/lib/utils";

export function StarButton({ id, starred }: { id: string; starred: boolean }) {
  const [on, setOn] = useOptimistic(starred);
  const [, start] = useTransition();
  return (
    <Button
      aria-label={on ? "Unstar question" : "Star question"}
      aria-pressed={on}
      onClick={() =>
        start(async () => {
          setOn(!on);
          const res = await updateQuestionAction(id, { starred: !on });
          if (!res.ok) toast.error(res.error ?? "Couldn't update.");
        })
      }
      size="icon"
      variant="outline"
    >
      <Star aria-hidden className={cn("h-4 w-4", on && "fill-warning text-warning")} />
    </Button>
  );
}

export function GenerateAnswerButton({ id }: { id: string }) {
  const [pending, start] = useTransition();
  return (
    <Button
      disabled={pending}
      onClick={() =>
        start(async () => {
          const res = await generateAnswerAction(id);
          if (!res.ok) toast.error(res.error ?? "Couldn't generate an answer.");
        })
      }
      variant="outline"
    >
      <Sparkles aria-hidden className="me-2 h-4 w-4" />
      {pending ? "Writing answer…" : "Generate model answer"}
    </Button>
  );
}

const SELF_RATINGS = [
  { label: "Got it", score: 90 },
  { label: "Partly", score: 60 },
  { label: "Missed it", score: 20 },
] as const;

type PracticeState = { error?: string; attempt?: Attempt; self?: boolean } | null;

export function PracticeForm({ id, ai }: { id: string; ai: boolean }) {
  const withKey = useIdempotencyKey();
  const [state, action, pending] = useActionState(async (_: PracticeState, fd: FormData): Promise<PracticeState> => {
    const answer = formText(fd, "answer");
    const rating = formText(fd, "rating");
    const score = rating ? Number(rating) : undefined;
    if (score === undefined && !answer) return { error: "Write your answer first." };
    const res = await withKey((key) => attemptAction(id, { answer, score }, key));
    if (!res.ok || !res.data) return { error: res.error ?? "Couldn't save the attempt." };
    return { attempt: res.data.attempt, self: score !== undefined };
  }, null);
  return (
    <form action={action} className="form-stack" onReset={(e) => state?.error && e.preventDefault()}>
      <Label htmlFor="q-answer">Your answer</Label>
      <Textarea
        id="q-answer"
        key={state?.attempt?.id ?? "answer"}
        maxLength={20000}
        name="answer"
        placeholder={ai ? "Answer from memory, then grade it with AI or rate yourself." : "Answer from memory (optional), then rate yourself."}
        rows={4}
      />
      {state?.error && <p className="text-sm text-destructive" role="alert">{state.error}</p>}
      {state?.attempt && (
        <p aria-live="polite" className="text-sm">
          {state.self ? "Saved. " : <>Scored <strong className="tabular-nums">{state.attempt.score}%</strong>. </>}
          {state.attempt.gaps.length > 0 && `Missing: ${state.attempt.gaps.join("; ")}. `}
          Your next review is scheduled from this. {state.attempt.score >= HIT_SCORE ? "That counts toward mastery." : `Mastery goes up once you score ${HIT_SCORE}% or more.`}
        </p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
        <div className="flex items-center gap-2">
          <span className="text-xs text-muted-foreground">Rate yourself</span>
          <div className="flex divide-x overflow-hidden rounded-md border">
            {SELF_RATINGS.map((r) => (
              <Button className="rounded-none" disabled={pending} key={r.label} name="rating" size="sm" type="submit" value={String(r.score)} variant="ghost">
                {r.label}
              </Button>
            ))}
          </div>
        </div>
        {ai && (
          <Button disabled={pending} size="sm" type="submit">
            <Sparkles aria-hidden className="me-2 size-4" />
            {pending ? "Saving…" : "Grade with AI"}
          </Button>
        )}
      </div>
    </form>
  );
}

export function NotesEditor({ id, notes }: { id: string; notes: string }) {
  const [state, action, pending] = useActionState(async (_: string | null, fd: FormData) => {
    const res = await updateQuestionAction(id, { notes: formText(fd, "notes") });
    return res.ok ? "Saved." : (res.error ?? "Couldn't save notes.");
  }, null);
  return (
    <form action={action} className="form-stack" onReset={(e) => e.preventDefault()}>
      <Label className="sr-only" htmlFor="q-notes">Notes</Label>
      <Textarea defaultValue={notes} id="q-notes" maxLength={20000} name="notes" placeholder="Your own notes, examples, links…" rows={10} />
      <div className="flex items-center gap-3">
        <Button disabled={pending} type="submit">{pending ? "Saving…" : "Save notes"}</Button>
        {state && <span aria-live="polite" className="text-sm text-muted-foreground">{state}</span>}
      </div>
    </form>
  );
}
