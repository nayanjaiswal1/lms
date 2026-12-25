"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import {
  Bookmark,
  ChevronLeft,
  ChevronRight,
  Clock,
  HelpCircle,
  Maximize,
  Pause,
  Send,
  ShieldAlert,
  TriangleAlert,
  X,
} from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ProctorBanner } from "@/components/assessments/proctor-banner";
import { formatCountdown } from "@/components/assessments/format-countdown";
import { ProctorPreflight } from "@/components/assessments/proctor-preflight";
import { MCQQuestion } from "@/components/shared/mcq-question";
import { FillBlankQuestion } from "@/components/shared/fill-blank-question";
import { CodeOrderQuestion } from "@/components/shared/code-order-question";
import { CodingQuestion } from "@/components/assessments/coding-question";
import { TranscriptInput } from "@/components/assessments/transcript-input";
import { SectionSidebar } from "@/components/assessments/section-sidebar";
import { SectionTabs } from "@/components/assessments/section-tabs";
import { QuestionPalette } from "@/components/assessments/question-palette";
import { useProctor } from "@/lib/assessments/use-proctor";
import { useCameraSetup } from "@/lib/assessments/use-camera-setup";
import {
  useAnswers,
  isAnswered,
  type AnswerValue,
  type MCQAnswer,
  type CodingAnswer,
  type TranscriptAnswer,
  type FillBlankAnswer,
  type CodeOrderAnswer,
} from "@/lib/assessments/use-answers";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import {
  saveAnswerAction,
  saveMarksAction,
  submitAttemptAction,
  recordEventAction,
} from "@/app/(app)/assessments/[id]/take/actions";
import ROUTES from "@/lib/routes";
import { AnswerSync } from "@/lib/assessments/answer-sync";
import {
  isCodingQuestion,
  isMCQQuestion,
  isSubjectiveQuestion,
  SESSION_SUPERSEDED_MESSAGE,
  QUESTION_TYPE_LABELS,
} from "@/lib/assessments/types";
import { cn } from "@/lib/utils";
import type { AttemptPayload, QuestionSection, StudentQuestion } from "@/lib/assessments/types";

interface TestRunnerProps {
  payload: AttemptPayload;
}

type Stage = "camera" | "active";
type Confirming = "none" | "submit" | "exit" | "rules" | "superseded";

function questionPrompt(q: StudentQuestion): string {
  const prompt = (q.content as { prompt?: unknown }).prompt;
  return typeof prompt === "string" ? prompt.trim() : "";
}

function proctorDurationSeconds(expiresAt: string | null, fallbackMinutes: number): number {
  if (!expiresAt) return fallbackMinutes * 60;
  return Math.max(1, Math.floor((new Date(expiresAt).getTime() - Date.now()) / 1000));
}

export function TestRunner({ payload }: TestRunnerProps) {
  const { attempt, questions: rawQuestions, answers: savedAnswers, resumed, proctoring, meta, session_token: sessionToken } = payload;
  const router = useRouter();

  const orderedQuestions = React.useMemo(() => {
    const groups = new Map<StudentQuestion["type"], StudentQuestion[]>();
    for (const q of rawQuestions) {
      const arr = groups.get(q.type);
      if (arr) arr.push(q);
      else groups.set(q.type, [q]);
    }
    return Array.from(groups.values()).flat();
  }, [rawQuestions]);

  const sections = React.useMemo(() => {
    const out: Omit<QuestionSection, "answeredCount">[] = [];
    orderedQuestions.forEach((q, i) => {
      const last = out[out.length - 1];
      if (last?.type === q.type) last.count += 1;
      else out.push({ type: q.type, label: QUESTION_TYPE_LABELS[q.type], startIndex: i, count: 1 });
    });
    return out;
  }, [orderedQuestions]);

  const { state, dispatch, answeredCount, markedCount } = useAnswers(orderedQuestions, savedAnswers);
  const cameraSetup = useCameraSetup(proctoring.require_camera);

  const [stage, setStage] = React.useState<Stage>("camera");
  const [confirming, setConfirming] = React.useState<Confirming>("none");

  const resultHref = ROUTES.assessmentResult(attempt.id);
  const submittedRef = React.useRef(false);
  const supersededRef = React.useRef(false);
  const { stopStream } = cameraSetup;

  const finishTo = React.useCallback(
    (message: string) => {
      toast(message);
      router.push(resultHref);
    },
    [router, resultHref],
  );

  const markSupersededIfNeeded = React.useCallback((error: string | undefined) => {
    if (error !== SESSION_SUPERSEDED_MESSAGE || supersededRef.current) return false;
    supersededRef.current = true;
    setConfirming("superseded");
    return true;
  }, []);

  const [answerSync] = React.useState(
    () =>
      new AnswerSync<AnswerValue>((qid, value) =>
        "transcript" in value
          ? saveAnswerAction(attempt.id, sessionToken, qid, null, 0, value.transcript)
          : saveAnswerAction(attempt.id, sessionToken, qid, value, 0),
      ),
  );

  const markSaverRef = React.useRef<DebouncedSaver<Record<string, boolean>> | null>(null);

  const toggleMark = (qid: string) => {
    const next = !state.markedForReview[qid];
    dispatch({ kind: "toggleMark", qid });
    markSaverRef.current ??= new DebouncedSaver<Record<string, boolean>>(
      (marks) => saveMarksAction(attempt.id, sessionToken, marks as Record<string, boolean>),
      {
        onError: (message) => {
          if (!markSupersededIfNeeded(message)) toast.error("Your review marks aren't saved yet.", { id: "marks-unsaved" });
        },
      },
    );
    markSaverRef.current.queue({ [qid]: next });
  };

  const flush = React.useCallback(
    async (qid: string, value: AnswerValue | undefined) => {
      if (!value) return;
      const res = await answerSync.save(qid, value);
      if (markSupersededIfNeeded(res.error) || res.ok) return;
      toast.error("Your answer isn't saved yet. We'll retry before you submit.", { id: "answer-unsaved" });
    },
    [answerSync, markSupersededIfNeeded],
  );

  const current = orderedQuestions[state.index];
  const currentAnswer = current ? state.answers[current.assessment_question_id] : undefined;
  const isCurrentMarked = current
    ? (state.markedForReview[current.assessment_question_id] ?? false)
    : false;

  const submit = React.useCallback(
    async (reason: string, automatic = false) => {
      if (submittedRef.current || supersededRef.current) return;
      submittedRef.current = true;
      if (current) {
        await flush(current.assessment_question_id, state.answers[current.assessment_question_id]);
      }
      await markSaverRef.current?.flush();
      const unsaved = await answerSync.settle();
      if (supersededRef.current) return;
      if (unsaved > 0 && !automatic) {
        submittedRef.current = false;
        toast.error(
          `${unsaved} answer${unsaved === 1 ? " is" : "s are"} not saved. Check your connection and submit again.`,
          { id: "answer-unsaved" },
        );
        return;
      }
      dispatch({ kind: "submitting", value: true });
      const res = await submitAttemptAction(attempt.id, sessionToken);
      if (!res.ok) {
        submittedRef.current = false;
        dispatch({ kind: "submitting", value: false });
        if (!markSupersededIfNeeded(res.error)) toast.error(res.error ?? "Could not submit.");
        return;
      }
      stopStream();
      if (document.fullscreenElement) void document.exitFullscreen().catch(() => undefined);
      finishTo(reason);
    },
    [answerSync, attempt.id, current, dispatch, finishTo, flush, markSupersededIfNeeded, sessionToken, state.answers, stopStream],
  );

  const proctor = useProctor({
    config: proctoring,
    enabled: stage === "active",
    durationSeconds: proctorDurationSeconds(attempt.expires_at, meta.duration_minutes),
    onEvent: async (event) => {
      const res = await recordEventAction(
        attempt.id,
        sessionToken,
        event.type,
        event.severity,
        event.metadata,
      );
      if (markSupersededIfNeeded(res.error)) return;
      if (res.autoSubmitted)
        void submit("Your test was submitted automatically due to a policy violation.", true);
    },
    onTimeUp: () => void submit("Time is up — your test was submitted.", true),
    onAutoSubmit: () => void submit("Your test was submitted because you exited fullscreen.", true),
  });

  const clearCurrentAnswer = React.useCallback(() => {
    if (!current) return;
    const qid = current.assessment_question_id;
    dispatch({ kind: "clearAnswer", qid });
    if (isMCQQuestion(current)) void flush(qid, { selected: [] });
    else if (isSubjectiveQuestion(current)) void flush(qid, { transcript: "" });
    else if (current.type === "fill_blank") void flush(qid, { blanks: [] });
    else if (current.type === "code_order") void flush(qid, { order: [] });
  }, [current, dispatch, flush]);

  const goto = (index: number) => {
    if (current)
      void flush(current.assessment_question_id, state.answers[current.assessment_question_id]);
    dispatch({ kind: "goto", index });
  };

  if (!current) {
    return (
      <div className="fixed inset-0 z-modal flex items-center justify-center bg-background">
        <p className="text-muted-foreground">This assessment has no questions.</p>
      </div>
    );
  }

  const isCoding = isCodingQuestion(current);

  const progressPct = orderedQuestions.length > 0 ? (answeredCount / orderedQuestions.length) * 100 : 0;
  const sectionsWithProgress: QuestionSection[] = sections.map((s) => ({
    ...s,
    answeredCount: orderedQuestions
      .slice(s.startIndex, s.startIndex + s.count)
      .filter((q) => isAnswered(state.answers[q.assessment_question_id])).length,
  }));

  return (
    <div className="fixed inset-0 z-modal bg-background">

      {confirming === "superseded" && (
        <div className="fixed inset-0 z-toast flex items-center justify-center bg-background p-4">
          <div className="w-full max-w-sm card-raised text-center shadow-raised">
            <span className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-destructive/10">
              <ShieldAlert aria-hidden className="h-6 w-6 text-destructive" />
            </span>
            <h2 className="text-lg font-semibold">Session moved to another device</h2>
            <p className="mt-2 text-sm text-muted-foreground">
              This attempt was reopened on another device or browser tab, which is now the
              active session. This window can no longer answer or submit — your progress up to
              the switch has been saved.
            </p>
          </div>
        </div>
      )}

      {stage === "camera" && (
        <div className="h-full overflow-y-auto">
          <ProctorPreflight
            meta={meta}
            proctoring={proctoring}
            resumed={resumed}
            setup={cameraSetup}
            onBegin={() => {
              if (proctoring.require_fullscreen) proctor.requestFullscreen();
              setStage("active");
            }}
          />
        </div>
      )}

      {stage === "active" && (
        <div className="relative flex h-full flex-col">

          <ProctorBanner
            answered={answeredCount}
            secondsLeft={proctor.secondsLeft}
            submitDisabled={state.submitting || proctor.secondsLeft === 0}
            total={orderedQuestions.length}
            violations={proctor.violations}
            onExit={() => setConfirming("exit")}
            onHelp={() => setConfirming("rules")}
            onSubmit={() => setConfirming("submit")}
          />

          <div className="relative flex flex-1 overflow-hidden">

            {confirming === "exit" && (
              <div className="absolute inset-0 z-overlay flex items-center justify-center bg-background/80 p-4 backdrop-blur-sm">
                <div className="w-full max-w-sm card-raised shadow-raised">
                  <div className="mb-4 flex flex-col items-center gap-3 text-center">
                    <span className="flex h-12 w-12 items-center justify-center rounded-full bg-destructive/10">
                      <TriangleAlert aria-hidden className="h-6 w-6 text-destructive" />
                    </span>
                    <div>
                      <h2 className="text-lg font-semibold">Exit test?</h2>
                      <p className="mt-1 text-sm text-muted-foreground">
                        Your answers are saved. The attempt stays open — check if retakes are
                        available to resume.
                      </p>
                    </div>
                  </div>
                  <div className="flex gap-3">
                    <Button
                      className="flex-1"
                      variant="outline"
                      onClick={() => setConfirming("none")}
                    >
                      Stay in test
                    </Button>
                    <Button
                      className="flex-1"
                      variant="destructive"
                      onClick={() => {
                        stopStream();
                        if (document.fullscreenElement)
                          void document.exitFullscreen().catch(() => undefined);
                        router.push(ROUTES.ASSESSMENTS);
                      }}
                    >
                      Exit
                    </Button>
                  </div>
                </div>
              </div>
            )}

            {confirming === "rules" && (
              <div className="absolute inset-0 z-overlay flex items-center justify-center bg-background/80 p-4 backdrop-blur-sm">
                <div className="w-full max-w-sm card-raised shadow-raised">
                  <div className="mb-4 flex flex-col items-center gap-3 text-center">
                    <span className="flex h-12 w-12 items-center justify-center rounded-full bg-primary/10">
                      <HelpCircle aria-hidden className="h-6 w-6 text-primary" />
                    </span>
                    <h2 className="text-lg font-semibold">Proctoring rules</h2>
                  </div>
                  <ul className="flex flex-col gap-1.5 text-sm text-muted-foreground">
                    {proctoring.require_camera && <li>Your camera is monitored during the test</li>}
                    {proctoring.allow_secondary_camera && (
                      <li>A secondary phone camera may also be active</li>
                    )}
                    {proctoring.require_fullscreen && (
                      <li>Fullscreen is required — leaving it triggers a flag</li>
                    )}
                    {proctoring.block_copy_paste && <li>Copy, paste, and right-click are blocked</li>}
                    {proctoring.max_tab_switches > 0 && (
                      <li>
                        Max {proctoring.max_tab_switches} tab switch
                        {proctoring.max_tab_switches !== 1 ? "es" : ""} allowed
                      </li>
                    )}
                    {proctoring.block_devtools && (
                      <li>Developer tools must stay closed during the test</li>
                    )}
                    {!proctoring.require_camera &&
                      !proctoring.allow_secondary_camera &&
                      !proctoring.require_fullscreen &&
                      !proctoring.block_copy_paste &&
                      proctoring.max_tab_switches === 0 &&
                      !proctoring.block_devtools && <li>No special proctoring rules for this test.</li>}
                  </ul>
                  <Button className="mt-5 w-full" variant="outline" onClick={() => setConfirming("none")}>
                    Close
                  </Button>
                </div>
              </div>
            )}

            {confirming === "submit" && (
              <div className="absolute inset-0 z-overlay flex items-center justify-center bg-background/80 p-4 backdrop-blur-sm">
                <div className="w-full max-w-sm card-raised shadow-raised">
                  <div className="mb-4 flex flex-col items-center gap-3 text-center">
                    <span className="flex h-12 w-12 items-center justify-center rounded-full bg-primary/10">
                      <Send aria-hidden className="h-6 w-6 text-primary" />
                    </span>
                    <div>
                      <h2 className="text-lg font-semibold">Submit test?</h2>
                      <p className="mt-1 text-sm text-muted-foreground">
                        {answeredCount} of {orderedQuestions.length} answered.{" "}
                        {answeredCount < orderedQuestions.length &&
                          `${orderedQuestions.length - answeredCount} question${
                            orderedQuestions.length - answeredCount !== 1 ? "s" : ""
                          } will be left blank.`}
                      </p>
                    </div>
                  </div>
                  <div className="flex gap-3">
                    <Button
                      className="flex-1"
                      disabled={state.submitting}
                      variant="outline"
                      onClick={() => setConfirming("none")}
                    >
                      Keep reviewing
                    </Button>
                    <Button
                      className="flex-1"
                      disabled={state.submitting || proctor.secondsLeft === 0}
                      onClick={() => void submit("Test submitted.")}
                    >
                      {state.submitting ? (
                        "Submitting…"
                      ) : (
                        <>
                          <Send aria-hidden /> Submit
                        </>
                      )}
                    </Button>
                  </div>
                </div>
              </div>
            )}

            <SectionSidebar currentType={current.type} sections={sectionsWithProgress} onJump={goto} />

            <div className={cn("flex-1", isCoding ? "flex flex-col overflow-hidden" : "overflow-y-auto")}>
              <div
                className={
                  isCoding
                    ? "flex h-full flex-col px-3 pb-3 pt-4 sm:px-4 lg:px-6"
                    :
                      // eslint-disable-next-line no-restricted-syntax -- see comment above
                      "page-container py-6"
                }
              >
                <SectionTabs currentType={current.type} sections={sectionsWithProgress} onJump={goto} />

                <div className={cn("flex select-none flex-col gap-2", isCoding ? "mb-3 shrink-0" : "mb-5")}>
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="flex items-baseline gap-1.5">
                      <span className="text-2xl font-bold tabular-nums">
                        Q{state.index + 1}
                      </span>
                      <span className="text-base text-muted-foreground">
                        of {orderedQuestions.length}
                      </span>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <Badge variant="secondary">{QUESTION_TYPE_LABELS[current.type]}</Badge>
                        <Badge className="capitalize" variant="secondary">
                          {current.difficulty}
                        </Badge>
                        <Badge className="tabular-nums" variant="outline">
                          {current.points} pt{current.points !== 1 ? "s" : ""}
                        </Badge>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        <Button
                          aria-label={isCurrentMarked ? "Remove review mark" : "Mark this question for review"}
                          className={cn(
                            "gap-2",
                            isCurrentMarked ? "border-primary text-primary" : "text-muted-foreground",
                          )}
                          size="sm"
                          variant="outline"
                          onClick={() => toggleMark(current.assessment_question_id)}
                        >
                          <Bookmark
                            aria-hidden
                            className={cn("h-3.5 w-3.5", isCurrentMarked && "fill-primary")}
                          />
                          {isCurrentMarked ? "Marked for review" : "Mark for review"}
                        </Button>
                        <Button
                          aria-label="Clear current answer"
                          className="gap-2 text-muted-foreground"
                          disabled={!currentAnswer}
                          size="sm"
                          variant="outline"
                          onClick={clearCurrentAnswer}
                        >
                          <X aria-hidden className="h-3.5 w-3.5" />
                          Clear answer
                        </Button>
                      </div>
                    </div>
                  </div>
                  {!questionPrompt(current).startsWith(current.title.trim()) && (
                    <p className="text-sm font-medium text-muted-foreground">{current.title}</p>
                  )}
                </div>

                {!isCodingQuestion(current) ? (
                  <div className="card-base select-none p-6">
                    {isMCQQuestion(current) ? (
                      <MCQQuestion
                        content={current.content}
                        selected={(currentAnswer as MCQAnswer | undefined)?.selected ?? []}
                        onToggle={(optionId, multiple) =>
                          dispatch({
                            kind: "toggleOption",
                            qid: current.assessment_question_id,
                            optionId,
                            multiple,
                          })
                        }
                      />
                    ) : current.type === "fill_blank" ? (
                      <FillBlankQuestion
                        blankCount={current.content.blank_count}
                        id={current.assessment_question_id}
                        prompt={current.content.prompt}
                        values={(currentAnswer as FillBlankAnswer | undefined)?.blanks ?? []}
                        onChange={(blanks) =>
                          dispatch({ kind: "setAnswer", qid: current.assessment_question_id, value: { blanks } })
                        }
                      />
                    ) : current.type === "code_order" ? (
                      <CodeOrderQuestion
                        blocks={current.content.blocks}
                        key={current.assessment_question_id}
                        order={(currentAnswer as CodeOrderAnswer | undefined)?.order ?? []}
                        prompt={current.content.prompt}
                        onChange={(order) =>
                          dispatch({ kind: "setAnswer", qid: current.assessment_question_id, value: { order } })
                        }
                      />
                    ) : (
                      <TranscriptInput
                        prompt={current.content.prompt}
                        value={(currentAnswer as TranscriptAnswer | undefined)?.transcript ?? ""}
                        onChange={(text) =>
                          dispatch({
                            kind: "setTranscript",
                            qid: current.assessment_question_id,
                            transcript: text,
                          })
                        }
                        onSave={(text) =>
                          void saveAnswerAction(
                            attempt.id,
                            sessionToken,
                            current.assessment_question_id,
                            null,
                            0,
                            text,
                          ).then((res) => markSupersededIfNeeded(res.error))
                        }
                      />
                    )}
                  </div>
                ) : (
                  <div className="min-h-0 flex-1">
                    <CodingQuestion
                      assessmentQuestionId={current.assessment_question_id}
                      attemptId={attempt.id}
                      content={current.content}
                      sessionToken={sessionToken}
                      value={currentAnswer as CodingAnswer | undefined}
                      onCode={(code, language) =>
                        dispatch({
                          kind: "setCode",
                          qid: current.assessment_question_id,
                          code,
                          language,
                        })
                      }
                      onLanguage={(language, starter) =>
                        dispatch({
                          kind: "setLanguage",
                          qid: current.assessment_question_id,
                          language,
                          starter,
                        })
                      }
                      onSuperseded={() => markSupersededIfNeeded(SESSION_SUPERSEDED_MESSAGE)}
                    />
                  </div>
                )}
              </div>
            </div>

            <QuestionPalette
              allowBacktrack={meta.allow_backtrack}
              answeredCount={answeredCount}
              answers={state.answers}
              cameraStream={cameraSetup.stream}
              currentIndex={state.index}
              markedCount={markedCount}
              markedForReview={state.markedForReview}
              phoneConnected={cameraSetup.phoneConnected}
              proctoring={proctoring}
              progressPct={progressPct}
              questions={orderedQuestions}
              onJump={goto}
            />
          </div>

          <div className="shrink-0 border-t border-border bg-background/95 px-4 py-3 backdrop-blur-sm sm:px-6">
            <div className="flex-between gap-3">
              <Button
                aria-label="Previous question"
                disabled={state.index === 0 || !meta.allow_backtrack}
                size="sm"
                variant="outline"
                onClick={() => goto(state.index - 1)}
              >
                <ChevronLeft aria-hidden />
                <span className="hidden sm:inline">Previous</span>
              </Button>
              <Button
                aria-label="Next question"
                disabled={proctor.secondsLeft === 0 || state.index === orderedQuestions.length - 1}
                size="sm"
                onClick={() => goto(state.index + 1)}
              >
                <span className="hidden sm:inline">Next</span>
                <ChevronRight aria-hidden />
              </Button>
            </div>
          </div>

          {proctoring.require_fullscreen && proctor.isFullscreenViolation && (
            <div className="absolute inset-0 z-overlay flex items-center justify-center bg-background p-4">
              <div className="w-full max-w-sm card-raised text-center shadow-raised">
                <span className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10">
                  <Pause aria-hidden className="h-6 w-6 text-primary" />
                </span>
                {proctoring.fullscreen_exit_action === "continue" ? (
                  <>
                    <h2 className="text-lg font-semibold">Questions Hidden</h2>
                    <p className="mt-2 text-sm text-muted-foreground">
                      You exited fullscreen. Questions are hidden but the timer is
                      still running.
                    </p>
                    <div className="mt-4 flex items-center justify-center gap-1.5 font-mono text-2xl font-bold tabular-nums text-destructive">
                      <Clock aria-hidden className="h-5 w-5" />
                      {formatCountdown(proctor.secondsLeft)}
                    </div>
                  </>
                ) : (
                  <>
                    <h2 className="text-lg font-semibold">Test Paused</h2>
                    <p className="mt-2 text-sm text-muted-foreground">
                      You exited fullscreen. The timer is frozen — return to
                      fullscreen to continue.
                    </p>
                    <div className="mt-4 flex items-center justify-center gap-1.5 font-mono text-2xl font-bold tabular-nums text-primary">
                      <Clock aria-hidden className="h-5 w-5" />
                      {formatCountdown(proctor.secondsLeft)}
                    </div>
                  </>
                )}
                <Button className="mt-5 w-full gap-2" onClick={proctor.requestFullscreen}>
                  <Maximize aria-hidden />
                  Return to Fullscreen
                </Button>
                <p className="mt-3 text-xs text-destructive">
                  Exiting fullscreen has been recorded as a violation.
                </p>
              </div>
            </div>
          )}

          {proctoring.block_devtools && proctor.devToolsOpen && (
            <div className="absolute inset-0 z-overlay flex items-center justify-center bg-background p-4">
              <div className="w-full max-w-sm card-raised border-destructive/30 text-center shadow-raised">
                <span className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-destructive/10">
                  <ShieldAlert aria-hidden className="h-6 w-6 text-destructive" />
                </span>
                <h2 className="text-lg font-semibold">Developer Tools Detected</h2>
                <p className="mt-2 text-sm text-muted-foreground">
                  Close the developer tools panel to resume your test. This event
                  has been recorded and flagged.
                </p>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
