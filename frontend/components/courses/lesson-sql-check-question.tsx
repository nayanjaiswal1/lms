"use client";

import { useState, useTransition } from "react";
import { CheckCircle2, Loader2, XCircle } from "lucide-react";
import { gradeQuery } from "@/lib/courses/sql-playground";
import { recordCheckAttemptAction } from "@/lib/courses/actions";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { CodeEditor } from "@nayanjaiswal1/kit/ui/code-editor";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { KnowledgeCheckQuestion } from "@/lib/courses/markdown";
import { InlineText } from "@/components/shared/prompt-renderer";
import { SqlResultCompare } from "@/components/courses/sql-result-compare";

interface LessonSqlCheckQuestionProps {
  index: number;
  moduleId: string;
  question: KnowledgeCheckQuestion;
}

type Outcome =
  | { kind: "idle" }
  | { kind: "correct" }
  | { kind: "incorrect"; reason?: string; expected?: string[][]; actual?: string[][] };

export function LessonSqlCheckQuestion({
  index,
  moduleId,
  question,
}: LessonSqlCheckQuestionProps) {
  const [query, setQuery] = useState(question.starter ?? "");
  const [outcome, setOutcome] = useState<Outcome>({ kind: "idle" });
  const [isPending, startTransition] = useTransition();
  const { markPassed, passedIds } = useModuleGate();
  const solved = outcome.kind === "correct" || passedIds.has(question.id);

  function submit() {
    startTransition(async () => {
      const graded = await gradeQuery(query, question.solution ?? "");
      await recordCheckAttemptAction({
        moduleID: moduleId,
        questionID: question.id,
        answer: { query },
        clientCorrect: graded.correct,
      });
      if (!graded.correct) {
        setOutcome({ kind: "incorrect", reason: graded.reason, expected: graded.expected, actual: graded.actual });
        return;
      }
      setOutcome({ kind: "correct" });
      markPassed(question.id);
    });
  }

  return (
    <div className="border-t border-border pt-4">
      <div className="overflow-hidden rounded-lg border border-border bg-card">
        <div className="border-b border-border px-3 py-2">
          <p className="text-base text-foreground">
            {index}. <InlineText text={question.prompt} />
          </p>
        </div>

        <CodeEditor
          height={`${Math.min(Math.max(query.split("\n").length, 4), 20) * 1.5}rem`}
          language="sql"
          value={query}
          onChange={(value) => setQuery(value ?? "")}
        />

        <div className="flex items-center justify-end gap-2 border-t border-border px-3 py-1.5">
          {solved ? (
            <p className="flex items-center gap-1.5 text-sm text-success">
              <CheckCircle2 aria-hidden className="h-4 w-4" />
              {outcome.kind === "correct" ? "Correct" : "You answered this correctly"}
            </p>
          ) : (
            <Button disabled={isPending} size="sm" onClick={submit}>
              {isPending ? <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" /> : "Check answer"}
            </Button>
          )}
        </div>

        {outcome.kind === "incorrect" && (
          <div className="border-t border-border px-3 py-2">
            <p className="flex items-center gap-1.5 text-xs text-destructive">
              <XCircle aria-hidden className="h-3.5 w-3.5" />
              {outcome.reason ?? "Not quite. Try again."}
            </p>
            {outcome.expected && outcome.actual && <SqlResultCompare actual={outcome.actual} expected={outcome.expected} />}
          </div>
        )}
      </div>
    </div>
  );
}
