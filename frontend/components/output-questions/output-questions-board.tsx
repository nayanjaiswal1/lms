"use client";

import { useState } from "react";
import { CheckCheck, Download, RotateCcw } from "lucide-react";
import { FormProvider, useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { OutputQuestionCard, type OutputAnswersForm } from "@/components/output-questions/output-question-card";
import { exportMarkdown, gradeAnswers, type Grade, type OutputQuestion } from "@/lib/output-questions/grade";

interface OutputQuestionsBoardProps {
  courseTitle: string;
  courseSlug: string;
  questions: OutputQuestion[];
}

export function OutputQuestionsBoard({ courseTitle, courseSlug, questions }: OutputQuestionsBoardProps) {
  const form = useForm<OutputAnswersForm>({ defaultValues: { answers: {} } });
  const [grade, setGrade] = useState<Grade | null>(null);

  const check = form.handleSubmit(({ answers }) => {
    const g = gradeAnswers(questions, answers);
    if (g.attempted === 0) {
      toast.error("Answer at least one question, then check.");
      return;
    }
    setGrade(g);
  });

  function clearGrade() {
    if (grade) setGrade(null);
  }

  function reset() {
    form.reset({ answers: {} });
    setGrade(null);
  }

  function exportForAI() {
    const md = exportMarkdown(courseTitle, questions, form.getValues("answers"), grade);
    const url = URL.createObjectURL(new Blob([md], { type: "text/markdown;charset=utf-8" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = `${courseSlug}-output-questions.md`;
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <FormProvider {...form}>
      <form className="space-y-4" noValidate onSubmit={check}>
        <div className="sticky top-0 z-sticky flex flex-wrap items-center gap-2 rounded-lg border border-border bg-background/95 p-3 backdrop-blur">
          <p aria-live="polite" className="mr-auto text-sm">
            {grade ? (
              <>
                <span className="font-semibold">{grade.correct} of {grade.attempted}</span> correct · {questions.length} questions
              </>
            ) : (
              <span className="text-muted-foreground">Answer any questions, then check them all at once.</span>
            )}
          </p>
          <Button size="sm" type="button" variant="ghost" onClick={reset}>
            <RotateCcw aria-hidden className="h-4 w-4" />
            Reset
          </Button>
          <Button size="sm" type="button" variant="outline" onClick={exportForAI}>
            <Download aria-hidden className="h-4 w-4" />
            Export for AI
          </Button>
          <Button size="sm" type="submit">
            <CheckCheck aria-hidden className="h-4 w-4" />
            Check answers
          </Button>
        </div>
        <div className="grid gap-4 md:grid-cols-2">
          {questions.map((q, i) => (
            <OutputQuestionCard index={i} key={q.id} question={q} verdict={grade?.verdicts[q.id]} onEdit={clearGrade} />
          ))}
        </div>
      </form>
    </FormProvider>
  );
}
