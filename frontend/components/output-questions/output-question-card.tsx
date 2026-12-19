"use client";

import { useState } from "react";
import { Check, Lightbulb, ListChecks, Play, X } from "lucide-react";
import { useFormContext } from "react-hook-form";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { LessonCodeRunner } from "@/components/courses/lesson-code-runner";
import { RUNNABLE_LANGUAGES, isRunnableLanguage } from "@/lib/courses/runnable-languages";
import { normalizeOutput, type OutputQuestion, type Verdict } from "@/lib/output-questions/grade";
import { cn } from "@/lib/utils";

export interface OutputAnswersForm {
  answers: Record<string, string>;
}

interface OutputQuestionCardProps {
  index: number;
  question: OutputQuestion;
  verdict?: Verdict;
  onEdit: () => void;
}

type Panel = "options" | "explain" | "run";

export function OutputQuestionCard({ index, question: q, verdict, onEdit }: OutputQuestionCardProps) {
  const [open, setOpen] = useState<Record<Panel, boolean>>({ options: false, explain: false, run: false });
  const { register, setValue, watch } = useFormContext<OutputAnswersForm>();
  const answer = watch(`answers.${q.id}`) ?? "";
  const toggle = (p: Panel) => setOpen((o) => ({ ...o, [p]: !o[p] }));
  const language = RUNNABLE_LANGUAGES[q.language] ?? q.language;
  const field = register(`answers.${q.id}`, { onChange: onEdit });
  const canRun = Boolean(verdict) && isRunnableLanguage(q.language);

  function pick(option: string) {
    setValue(`answers.${q.id}`, option, { shouldDirty: true });
    onEdit();
  }

  return (
    <article
      aria-labelledby={`oq-${q.id}`}
      className="flex min-w-0 flex-col gap-2.5 border-b border-border py-5"
    >
      <header className="flex items-center gap-2">
        <span className="font-mono text-xs font-semibold text-muted-foreground">{String(index + 1).padStart(2, "0")}</span>
        <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
          {language} · {q.topic}
        </span>
        <Button aria-label="Show options" aria-pressed={open.options} size="icon" type="button" variant="ghost" onClick={() => toggle("options")}>
          <ListChecks aria-hidden className="h-4 w-4" />
        </Button>
        <Button aria-label="Explain" aria-pressed={open.explain} size="icon" type="button" variant="ghost" onClick={() => toggle("explain")}>
          <Lightbulb aria-hidden className="h-4 w-4" />
        </Button>
        {canRun && (
          <Button aria-label="Run the code" aria-pressed={open.run} size="icon" type="button" variant="ghost" onClick={() => toggle("run")}>
            <Play aria-hidden className="h-4 w-4" />
          </Button>
        )}
      </header>

      <h3 className="text-sm font-semibold" id={`oq-${q.id}`}>{q.prompt}</h3>

      <pre className="overflow-x-auto rounded-md border border-terminal-border bg-terminal px-3 py-2 font-mono text-xs leading-relaxed text-terminal-foreground">
        {q.code.replace(/\n+$/, "").split("\n").map((line, i) => (
          <span className="block" key={i}>
            <span aria-hidden className="mr-3 inline-block w-4 select-none text-right text-terminal-muted-foreground">{i + 1}</span>
            {line}
          </span>
        ))}
      </pre>

      <label className="sr-only" htmlFor={`oq-answer-${q.id}`}>
        Your predicted output
      </label>
      <Textarea
        id={`oq-answer-${q.id}`}
        aria-describedby={verdict ? `oq-verdict-${q.id}` : undefined}
        aria-invalid={verdict === "wrong" || undefined}
        className={cn(
          "min-h-14 resize-y border-terminal-border bg-terminal font-mono text-xs text-terminal-foreground duration-fast placeholder:text-terminal-muted-foreground",
          "hover:border-input focus:border-ring disabled:hover:border-terminal-border",
          verdict === "correct" && "border-success hover:border-success",
          verdict === "wrong" && "hover:border-destructive",
        )}
        placeholder="> predicted output"
        rows={2}
        spellCheck={false}
        {...field}
      />

      {open.options && (
        <ul aria-label="Options" className="flex flex-wrap gap-1.5">
          {q.options.map((o) => {
            const chosen = normalizeOutput(answer) === normalizeOutput(o);
            return (
              <li key={o}>
                <Button
                  aria-pressed={chosen}
                  className={cn("h-auto min-h-9 whitespace-pre px-2.5 py-1.5 text-left font-mono text-xs", chosen && "border-primary")}
                  size="sm"
                  type="button"
                  variant="outline"
                  onClick={() => pick(o)}
                >
                  {o.replace(/\n+$/, "")}
                </Button>
              </li>
            );
          })}
        </ul>
      )}

      {verdict && (
        <output className="flex flex-wrap items-start gap-x-2 gap-y-1 text-xs" id={`oq-verdict-${q.id}`}>
          <span className={cn("flex items-center gap-1 font-semibold", verdict === "correct" ? "text-success" : "text-destructive")}>
            {verdict === "correct" ? <Check aria-hidden className="h-3.5 w-3.5" /> : <X aria-hidden className="h-3.5 w-3.5" />}
            {verdict === "correct" ? "Correct" : "Expected"}
          </span>
          {verdict === "wrong" && <pre className="min-w-0 flex-1 overflow-x-auto rounded-sm bg-muted px-2 py-1 font-mono text-xs">{q.expected_output}</pre>}
        </output>
      )}

      {(open.explain || verdict === "wrong") && <p className="ai-surface rounded-md px-3 py-2 text-xs leading-relaxed">{q.explanation}</p>}

      {open.run && <LessonCodeRunner initialCode={q.code} language={q.language} />}
    </article>
  );
}
