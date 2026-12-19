"use client";

import { useState } from "react";
import { CheckCircle2, Eye, EyeOff, Lightbulb, Play, XCircle } from "lucide-react";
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

  function pick(option: string) {
    setValue(`answers.${q.id}`, option, { shouldDirty: true });
    onEdit();
  }

  return (
    <article
      aria-labelledby={`oq-${q.id}`}
      className={cn(
        "card-base flex min-w-0 flex-col gap-3 p-4",
        verdict === "correct" && "border-success",
        verdict === "wrong" && "border-destructive",
      )}
    >
      <header className="flex items-center gap-2">
        <span className="rounded-sm bg-muted px-1.5 py-0.5 font-mono text-xs font-semibold">{String(index + 1).padStart(2, "0")}</span>
        <span className="min-w-0 truncate text-xs text-muted-foreground">
          {language} · {q.topic}
        </span>
        <Button className="ml-auto" size="sm" type="button" variant="outline" aria-expanded={open.explain} onClick={() => toggle("explain")}>
          <Lightbulb aria-hidden className="h-3.5 w-3.5" />
          Explain
        </Button>
      </header>

      <h3 className="text-base font-semibold" id={`oq-${q.id}`}>{q.prompt}</h3>

      <pre className="overflow-x-auto rounded-lg bg-code p-3 font-mono text-xs leading-relaxed text-code-foreground">
        {q.code.replace(/\n+$/, "").split("\n").map((line, i) => (
          <span className="block" key={i}>
            <span aria-hidden className="mr-3 inline-block w-4 select-none text-right text-code-muted">{i + 1}</span>
            {line}
          </span>
        ))}
      </pre>

      <label className="text-xs font-medium text-muted-foreground" htmlFor={`oq-answer-${q.id}`}>
        Your predicted output
      </label>
      <Textarea
        id={`oq-answer-${q.id}`}
        className="min-h-20 font-mono text-xs"
        placeholder="Type exactly what it prints, one line per line"
        spellCheck={false}
        {...field}
      />

      <div className="flex flex-wrap gap-2">
        <Button size="sm" type="button" variant="ghost" aria-expanded={open.options} onClick={() => toggle("options")}>
          {open.options ? <EyeOff aria-hidden className="h-3.5 w-3.5" /> : <Eye aria-hidden className="h-3.5 w-3.5" />}
          {open.options ? "Hide options" : "Show options"}
        </Button>
        {verdict && isRunnableLanguage(q.language) && (
          <Button size="sm" type="button" variant="ghost" aria-expanded={open.run} onClick={() => toggle("run")}>
            <Play aria-hidden className="h-3.5 w-3.5" />
            {open.run ? "Hide runner" : "Run it"}
          </Button>
        )}
      </div>

      {open.options && (
        <ul aria-label="Options" className="grid gap-2">
          {q.options.map((o) => {
            const chosen = normalizeOutput(answer) === normalizeOutput(o);
            return (
              <li key={o}>
                <Button
                  aria-pressed={chosen}
                  className={cn("h-auto w-full justify-start whitespace-pre-wrap py-2 text-left font-mono text-xs", chosen && "border-primary")}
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
        <output className="block space-y-1">
          <p className={cn("flex items-center gap-1.5 text-sm font-semibold", verdict === "correct" ? "text-success" : "text-destructive")}>
            {verdict === "correct" ? <CheckCircle2 aria-hidden className="h-4 w-4" /> : <XCircle aria-hidden className="h-4 w-4" />}
            {verdict === "correct" ? "Correct" : "Not quite. Expected output:"}
          </p>
          {verdict === "wrong" && <pre className="rounded-md bg-muted p-2 font-mono text-xs">{q.expected_output}</pre>}
        </output>
      )}

      {(open.explain || verdict === "wrong") && <p className="ai-surface rounded-md p-3 text-sm">{q.explanation}</p>}

      {open.run && <LessonCodeRunner initialCode={q.code} language={q.language} />}
    </article>
  );
}
