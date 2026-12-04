"use client";

import { useState, useTransition } from "react";
import { CheckCircle2, Loader2, XCircle } from "lucide-react";
import { recordCheckAttemptAction } from "@/lib/courses/actions";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { KnowledgeCheckQuestion } from "@/lib/courses/markdown";

interface LessonMcqQuestionProps {
  index: number;
  moduleId: string;
  question: KnowledgeCheckQuestion;
}

type Outcome = { kind: "idle" } | { kind: "correct"; explanation?: string } | { kind: "incorrect" };

// The mcq-typed sibling of LessonSqlCheckQuestion inside an embedded
// knowledge check. Grading happens server-side (RecordCheckAttempt compares
// the selection against the module's stored answer key) — this component
// never sees or trusts a correctness claim from anywhere but the response.
export function LessonMcqQuestion({ index, moduleId, question }: LessonMcqQuestionProps) {
  const [selected, setSelected] = useState<string | null>(null);
  const [outcome, setOutcome] = useState<Outcome>({ kind: "idle" });
  const [isPending, startTransition] = useTransition();
  const { markPassed } = useModuleGate();
  const solved = outcome.kind === "correct";

  function submit() {
    if (!selected) return;
    startTransition(async () => {
      const result = await recordCheckAttemptAction({
        moduleID: moduleId,
        questionID: question.id,
        answer: { selected },
      });
      if (result.ok && result.data?.is_correct) {
        setOutcome({ kind: "correct", explanation: result.data.explanation });
        markPassed(question.id);
      } else {
        setOutcome({ kind: "incorrect" });
      }
    });
  }

  return (
    <div className="flex flex-col gap-4 border-t border-border pt-4">
      <p className="text-base text-foreground">
        {index}. {question.prompt}
      </p>

      <RadioGroup className="flex flex-col gap-0" disabled={solved} value={selected ?? undefined} onValueChange={setSelected}>
        {question.options?.map((option) => (
          <label
            className="flex cursor-pointer items-center gap-3 border-b border-border px-2 py-2.5 text-base last:border-b-0 text-foreground transition-colors duration-fast hover:bg-muted"
            htmlFor={`${question.id}-${option.id}`}
            key={option.id}
          >
            <RadioGroupItem id={`${question.id}-${option.id}`} value={option.id} />
            {option.text}
          </label>
        ))}
      </RadioGroup>

      <div className="flex items-center justify-between gap-3">
        <div className="text-sm">
          {outcome.kind === "incorrect" && (
            <p className="flex items-center gap-1.5 text-destructive">
              <XCircle aria-hidden className="h-4 w-4" />
              Incorrect, try again
            </p>
          )}
          {solved && (
            <p className="flex items-center gap-1.5 text-success">
              <CheckCircle2 aria-hidden className="h-4 w-4" />
              Correct
            </p>
          )}
        </div>
        <Button disabled={!selected || isPending || solved} size="sm" onClick={submit}>
          {isPending ? <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" /> : "Check answer"}
        </Button>
      </div>
      {outcome.kind === "correct" && outcome.explanation && <p className="text-sm text-muted-foreground">{outcome.explanation}</p>}
    </div>
  );
}
