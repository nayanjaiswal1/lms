"use client";

import { useActionState, useOptimistic, useTransition } from "react";
import { Sparkles, Star } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { attemptAction, generateAnswerAction, updateQuestionAction } from "@/lib/interview-bank/actions";
import { type Attempt, formText } from "@/lib/interview-bank/types";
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
      <Sparkles aria-hidden className="mr-2 h-4 w-4" />
      {pending ? "Writing answer…" : "Generate model answer"}
    </Button>
  );
}

export function AttemptForm({ id }: { id: string }) {
  const withKey = useIdempotencyKey();
  const [state, action, pending] = useActionState(
    async (_: { error?: string; attempt?: Attempt } | null, fd: FormData) => {
      const answer = formText(fd, "answer");
      if (!answer) return { error: "Write your answer first." };
      const res = await withKey((key) => attemptAction(id, answer, key));
      if (!res.ok || !res.data) return { error: res.error ?? "Couldn't grade the answer." };
      return { attempt: res.data.attempt };
    },
    null,
  );
  return (
    <form action={action} className="form-stack">
      <Label htmlFor="qb-answer">Answer it now</Label>
      <Textarea id="qb-answer" maxLength={20000} name="answer" placeholder="Answer as you would in the interview. It is AI-graded." rows={6} />
      {state?.error && <p className="text-sm text-destructive" role="alert">{state.error}</p>}
      {state?.attempt && (
        <p aria-live="polite" className="text-sm">
          Scored <strong className="tabular-nums">{state.attempt.score}%</strong>.
          {state.attempt.gaps.length > 0 && ` Missing: ${state.attempt.gaps.join("; ")}`}
        </p>
      )}
      <Button className="self-start" disabled={pending} type="submit">{pending ? "Grading…" : "Submit attempt"}</Button>
    </form>
  );
}

export function NotesEditor({ id, notes }: { id: string; notes: string }) {
  const [state, action, pending] = useActionState(async (_: string | null, fd: FormData) => {
    const res = await updateQuestionAction(id, { notes: formText(fd, "notes") });
    return res.ok ? "Saved." : (res.error ?? "Couldn't save notes.");
  }, null);
  return (
    <form action={action} className="form-stack">
      <Label className="sr-only" htmlFor="qb-notes">Notes</Label>
      <Textarea defaultValue={notes} id="qb-notes" maxLength={20000} name="notes" placeholder="Your own notes, examples, links…" rows={10} />
      <div className="flex items-center gap-3">
        <Button disabled={pending} type="submit">{pending ? "Saving…" : "Save notes"}</Button>
        {state && <span aria-live="polite" className="text-sm text-muted-foreground">{state}</span>}
      </div>
    </form>
  );
}
