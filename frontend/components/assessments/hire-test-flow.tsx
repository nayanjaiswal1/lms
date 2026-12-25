"use client";

import * as React from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { CheckCircle, XCircle } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { startPublicAttemptAction, submitPublicAttemptAction } from "@/lib/public/actions";
import type { PublicAnswer, PublicTestInfo, PublicQuestion, PublicSubmitResult } from "@/lib/server/public";
import { CodeOrderQuestion } from "@/components/shared/code-order-question";
import { FillBlankQuestion } from "@/components/shared/fill-blank-question";
import { isAnswered } from "@/lib/assessments/use-answers";
import { InlineText } from "@/components/shared/prompt-renderer";

interface Props {
  code: string;
  testInfo: PublicTestInfo;
}

type FlowState =
  | { stage: "landing" }
  | { stage: "taking"; token: string; name: string; questions: PublicQuestion[]; meta: SessionMeta }
  | { stage: "done"; name: string; result: PublicSubmitResult };

interface SessionMeta {
  title: string;
  duration_minutes: number;
  allow_backtrack: boolean;
  total_points: number;
  pass_percentage: number;
}

const LandingSchema = z.object({
  name: z.string().min(2, "Name must be at least 2 characters."),
  email: z.string().email("Enter a valid email."),
  phone: z.string().optional(),
});
type LandingFormData = z.infer<typeof LandingSchema>;

function LandingForm({
  code,
  onStarted,
}: {
  code: string;
  onStarted: (data: { token: string; name: string; questions: PublicQuestion[]; meta: SessionMeta }) => void;
}) {
  const form = useForm<LandingFormData>({
    resolver: zodResolver(LandingSchema),
    defaultValues: { name: "", email: "", phone: "" },
  });

  const onSubmit = async (data: LandingFormData) => {
    const res = await startPublicAttemptAction(code, {
      name: data.name,
      email: data.email,
      phone: data.phone || undefined,
    });
    if (!res.ok || !res.data) {
      toast.error(res.error ?? "Could not start the test.");
      return;
    }
    onStarted({
      token: res.data.session_token,
      name: data.name,
      questions: res.data.questions,
      meta: res.data.meta,
    });
  };

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <FormInputField control={form.control} label="Full Name" name="name" placeholder="Jane Smith" />
        <FormInputField control={form.control} label="Email" name="email" placeholder="jane@company.com" type="email" />
        <FormInputField control={form.control} label="Phone (optional)" name="phone" placeholder="+1 555 000 0000" />
        <Button className="w-full" disabled={form.formState.isSubmitting} size="lg" type="submit">
          {form.formState.isSubmitting ? "Starting…" : "Start Test"}
        </Button>
      </form>
    </Form>
  );
}

function TestRunner({
  code,
  token,
  questions,
  meta,
  onDone,
}: {
  code: string;
  token: string;
  questions: PublicQuestion[];
  meta: SessionMeta;
  onDone: (result: PublicSubmitResult) => void;
}) {
  const [answers, setAnswers] = React.useState<Record<string, PublicAnswer>>({});
  const [submitting, setSubmitting] = React.useState(false);
  const [index, setIndex] = React.useState(0);
  const q = questions[index];

  const toggle = (aqId: string, optionId: string, multiple: boolean) => {
    setAnswers((prev) => {
      const saved = prev[aqId];
      const current = saved && "selected" in saved ? saved.selected : [];
      if (!multiple) return { ...prev, [aqId]: { selected: [optionId] } };
      const selected = current.includes(optionId) ? current.filter((id) => id !== optionId) : [...current, optionId];
      return { ...prev, [aqId]: { selected } };
    });
  };

  const handleSubmit = async () => {
    setSubmitting(true);
    const res = await submitPublicAttemptAction(code, token, answers);
    setSubmitting(false);
    if (!res.ok || !res.data) {
      toast.error(res.error ?? "Could not submit. Try again.");
      return;
    }
    onDone(res.data);
  };

  if (!q) return null;

  const isMultiple = q.content.multiple ?? false;
  const answer = answers[q.assessment_question_id];
  const selected = answer && "selected" in answer ? answer.selected : [];
  const answeredCount = Object.values(answers).filter(isAnswered).length;

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="sticky top-0 z-sticky border-b border-border bg-background/95 backdrop-blur">
        {/* eslint-disable-next-line no-restricted-syntax -- nested sticky header row, not the page shell: py-3 is the header's own internal spacing */}
        <div className="page-container flex-between py-3">
          <div className="flex flex-col gap-0.5">
            <span className="text-sm font-semibold">{meta.title}</span>
            <span className="text-xs text-muted-foreground">
              {answeredCount} / {questions.length} answered
            </span>
          </div>
          <Button disabled={submitting} size="sm" onClick={handleSubmit}>
            {submitting ? "Submitting…" : "Submit Test"}
          </Button>
        </div>
      </header>

      {/* eslint-disable-next-line no-restricted-syntax -- standalone public test shell with its own min-h-dvh wrapper, no .app-content ancestor */}
      <main className="page-container flex flex-1 flex-col gap-6 py-8">
        <div className="flex flex-wrap gap-2">
          {questions.map((question, i) => {
            const done = isAnswered(answers[question.assessment_question_id]);
            return (
              <Button className={`flex h-8 w-8 items-center justify-center rounded-md border text-sm font-medium transition-colors duration-fast ease-smooth ${
                  i === index
                    ? "border-primary bg-primary text-primary-foreground"
                    : done
                      ? "border-primary/30 bg-primary/10 text-primary"
                      : "border-border bg-muted text-muted-foreground hover:border-primary/50"
                }`}
                key={question.assessment_question_id}
                type="button"
                variant="unstyled"
                onClick={() => setIndex(i)}
              >
                {i + 1}
              </Button>
            );
          })}
        </div>

        <div className="card-base p-6">
          <div className="mb-1 flex-between gap-2">
            <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
              Question {index + 1} of {questions.length}
            </span>
            <span className="text-xs text-muted-foreground">{q.points} pt{q.points !== 1 ? "s" : ""}</span>
          </div>
          {q.type === "fill_blank" ? (
            <FillBlankQuestion
              blankCount={q.content.blank_count ?? 0}
              id={q.assessment_question_id}
              prompt={q.content.prompt}
              values={answer && "blanks" in answer ? answer.blanks : []}
              onChange={(blanks) => setAnswers((prev) => ({ ...prev, [q.assessment_question_id]: { blanks } }))}
            />
          ) : q.type === "code_order" ? (
            <CodeOrderQuestion
              blocks={q.content.blocks ?? []}
              key={q.assessment_question_id}
              order={answer && "order" in answer ? answer.order : []}
              prompt={q.content.prompt}
              onChange={(order) => setAnswers((prev) => ({ ...prev, [q.assessment_question_id]: { order } }))}
            />
          ) : (
            <p className="mt-3 text-base font-medium leading-relaxed"><InlineText text={q.content.prompt} /></p>
          )}
          {isMultiple && (
            <p className="mt-1 text-xs text-muted-foreground">Select all that apply.</p>
          )}

          <div className="mt-5 flex flex-col gap-3">
            {(q.content.options ?? []).map((opt) => {
              const isSelected = selected.includes(opt.id);
              return (
                <Button className={`flex items-start gap-3 rounded-lg border p-4 text-start text-sm transition-colors duration-fast ease-smooth ${
                    isSelected
                      ? "border-primary bg-primary/10 font-medium text-foreground"
                      : "border-border bg-card hover:border-primary/40 hover:bg-muted"
                  }`}
                  key={opt.id}
                  type="button"
                  variant="unstyled"
                  onClick={() => toggle(q.assessment_question_id, opt.id, isMultiple)}
                >
                  <span
                    aria-hidden
                    className={`mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full border ${
                      isSelected ? "border-primary bg-primary" : "border-muted-foreground"
                    }`}
                  >
                    {isSelected && <span className="h-2 w-2 rounded-full bg-primary-foreground" />}
                  </span>
                  <InlineText text={opt.text} />
                </Button>
              );
            })}
          </div>
        </div>

        <div className="flex justify-between gap-3">
          <Button
            disabled={index === 0}
            size="sm"
            variant="outline"
            onClick={() => setIndex((i) => i - 1)}
          >
            Previous
          </Button>
          {index < questions.length - 1 ? (
            <Button size="sm" variant="outline" onClick={() => setIndex((i) => i + 1)}>
              Next
            </Button>
          ) : (
            <Button disabled={submitting} size="sm" onClick={handleSubmit}>
              {submitting ? "Submitting…" : "Submit Test"}
            </Button>
          )}
        </div>
      </main>
    </div>
  );
}

function ResultView({ name, result }: { name: string; result: PublicSubmitResult }) {
  const passed = result.show_results && result.passed;
  return (
    <main className="flex min-h-dvh items-center justify-center p-4">
      <div className="w-full max-w-md">
        <div className="card-base flex flex-col items-center gap-6 p-8 text-center">
          {result.show_results && !passed ? (
            <XCircle aria-hidden className="h-16 w-16 text-destructive" />
          ) : (
            <CheckCircle aria-hidden className="h-16 w-16 text-primary" />
          )}
          {result.show_results ? (
            <>
              <div>
                <p className="text-muted-foreground">Well done, {name}!</p>
                <h1 className="page-title mt-1 tabular-nums">
                  {result.percentage.toFixed(0)}%
                </h1>
                <p className={`mt-1 font-semibold ${passed ? "text-primary" : "text-destructive"}`}>
                  {passed ? "Passed" : "Not Passed"}
                </p>
              </div>
              <div className="grid w-full grid-cols-2 gap-3">
                <div className="card-base p-4">
                  <p className="text-2xl font-bold tabular-nums">{result.score.toFixed(0)}</p>
                  <p className="text-xs text-muted-foreground">Score</p>
                </div>
                <div className="card-base p-4">
                  <p className="text-2xl font-bold tabular-nums">{result.max_score.toFixed(0)}</p>
                  <p className="text-xs text-muted-foreground">Max score</p>
                </div>
              </div>
            </>
          ) : (
            <div>
              <p className="text-muted-foreground">Thank you, {name}!</p>
              <h1 className="page-title mt-1">Test submitted</h1>
            </div>
          )}
          <p className="text-sm text-muted-foreground">
            Your {result.show_results ? "result has" : "answers have"} been recorded. You may close this window.
          </p>
        </div>
      </div>
    </main>
  );
}

export function HireTestFlow({ code, testInfo }: Props) {
  const [flow, setFlow] = React.useState<FlowState>({ stage: "landing" });

  if (flow.stage === "done") {
    return <ResultView name={flow.name} result={flow.result} />;
  }

  if (flow.stage === "taking") {
    return (
      <TestRunner
        code={code}
        meta={flow.meta}
        questions={flow.questions}
        token={flow.token}
        onDone={(result) =>
          setFlow({ stage: "done", name: flow.name, result })
        }
      />
    );
  }

  return (
    <main className="flex min-h-dvh items-center justify-center p-4">
      <div className="w-full max-w-md">
        <div className="card-base p-8">
          <div className="mb-6 text-center">
            <h1 className="page-title">{testInfo.title}</h1>
            {testInfo.description && (
              <p className="mt-2 text-muted-foreground">{testInfo.description}</p>
            )}
            <div className="mt-4 flex justify-center gap-6 text-sm text-muted-foreground">
              <span>{testInfo.question_count} question{testInfo.question_count !== 1 ? "s" : ""}</span>
              <span>{testInfo.duration_minutes} min</span>
              <span>Pass: {testInfo.pass_percentage}%</span>
            </div>
          </div>
          <LandingForm
            code={code}
            onStarted={(data) =>
              setFlow({
                stage: "taking",
                token: data.token,
                name: data.name,
                questions: data.questions,
                meta: data.meta,
              })
            }
          />
        </div>
      </div>
    </main>
  );
}
