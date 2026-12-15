"use client";

import { useState, useTransition } from "react";
import { CheckCircle2, Loader2, XCircle } from "lucide-react";
import { recordCheckAttemptAction } from "@/lib/courses/actions";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { RadioGroup, RadioGroupItem } from "@nayanjaiswal1/kit/ui/radio-group";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { KnowledgeCheckQuestion } from "@/lib/courses/markdown";
import { InlineText } from "@/components/shared/prompt-renderer";

interface LessonMcqQuestionProps {
  index: number;
  moduleId: string;
  question: KnowledgeCheckQuestion;
}

type Outcome =
  | { kind: "idle" }
  | { kind: "correct"; explanation?: string }
  | { kind: "incorrect"; explanation?: string }
  | { kind: "error"; message: string };

export function LessonMcqQuestion({ index, moduleId, question }: LessonMcqQuestionProps) {
  const [selected, setSelected] = useState<string | null>(null);
  const [outcome, setOutcome] = useState<Outcome>({ kind: "idle" });
  const [isPending, startTransition] = useTransition();
  const { markPassed, passedIds } = useModuleGate();
  const solved = outcome.kind === "correct" || passedIds.has(question.id);

  function submit() {
    if (!selected) return;
    startTransition(async () => {
      const result = await recordCheckAttemptAction({
        moduleID: moduleId,
        questionID: question.id,
        answer: { selected },
      });
      if (!result.ok || !result.data) {
        setOutcome({ kind: "error", message: result.error ?? "Could not check your answer. Try again." });
      } else if (result.data.is_correct) {
        setOutcome({ kind: "correct", explanation: result.data.explanation });
        markPassed(question.id);
      } else {
        setOutcome({ kind: "incorrect", explanation: result.data.explanation });
      }
    });
  }

  return (
    <fieldset aria-labelledby={`${question.id}-prompt`} className="flex min-w-0 flex-col gap-4 border-t border-border pt-4">
      <p className="text-base text-foreground" id={`${question.id}-prompt`}>
        {index}. <InlineText text={question.prompt} />
      </p>

      <RadioGroup aria-labelledby={`${question.id}-prompt`} className="flex flex-col gap-0" disabled={solved} value={selected ?? undefined} onValueChange={(v) => { setSelected(v); setOutcome({ kind: "idle" }); }}>
        {question.options?.map((option) => (
          <label
            className="flex cursor-pointer items-center gap-3 border-b border-border px-2 py-2.5 text-base last:border-b-0 text-foreground transition-colors duration-fast hover:bg-muted"
            htmlFor={`${question.id}-${option.id}`}
            key={option.id}
          >
            <RadioGroupItem id={`${question.id}-${option.id}`} value={option.id} />
            <InlineText text={option.text} />
          </label>
        ))}
      </RadioGroup>

      <div className="flex items-center justify-between gap-3">
        <output className="block text-sm">
          {outcome.kind === "incorrect" && (
            <span className="flex items-center gap-1.5 text-destructive">
              <XCircle aria-hidden className="h-4 w-4" />
              {outcome.explanation ? "Not quite. Here is why:" : "Not quite. Read the part above again and try another option."}
            </span>
          )}
          {outcome.kind === "error" && <span className="text-destructive">{outcome.message}</span>}
          {solved && (
            <span className="flex items-center gap-1.5 text-success">
              <CheckCircle2 aria-hidden className="h-4 w-4" />
              {outcome.kind === "correct" ? "Correct" : "You answered this correctly"}
            </span>
          )}
        </output>
        {!solved && (
          <Button disabled={!selected || isPending} size="sm" onClick={submit}>
            {isPending ? <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" /> : "Check answer"}
          </Button>
        )}
      </div>
      {(outcome.kind === "correct" || outcome.kind === "incorrect") && outcome.explanation && (
        <p className="text-sm text-muted-foreground">
          <InlineText text={outcome.explanation} />
        </p>
      )}
    </fieldset>
  );
}
