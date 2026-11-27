"use client";

import { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import type { RunResult } from "@/lib/assessments/types";
import type { ActionResult } from "@/lib/server/api";
import { RunCache } from "@/lib/courses/run-cache";
import { runPracticeAction, submitPracticeAction } from "@/lib/courses/practice-actions";
import type { PracticeProblem, PracticeVerdict } from "@/lib/courses/practice-types";

export interface PracticeRun {
  problemId: string;
  kind: "run" | "submit";
  tab: "testcase" | "result";
  running: boolean;
  result: RunResult | null;
  verdict: PracticeVerdict | null;
  error: string | null;
  /** The result of an earlier run of exactly this code, shown without running it again. */
  cached: boolean;
}

const IDLE: PracticeRun = { problemId: "", kind: "run", tab: "testcase", running: false, result: null, verdict: null, error: null, cached: false };
const FAILED = "Could not run your code. Try again.";
// Longer than the code engine's own 30s limit, so it only fires when a reply is lost on the way back.
const REPLY_DEADLINE_MS = 45_000;
const NO_REPLY = "No reply after 45 seconds. Check Submissions before submitting again, and reload the page if this keeps happening.";

/** The action's reply, or an error result once the deadline passes, so Run and Submit never stay disabled. */
function withDeadline<T>(reply: Promise<ActionResult<T>>): Promise<ActionResult<T>> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const deadline = new Promise<ActionResult<T>>((resolve) => {
    timer = setTimeout(() => resolve({ error: NO_REPLY }), REPLY_DEADLINE_MS);
  });
  return Promise.race([reply, deadline]).finally(() => clearTimeout(timer));
}

/** Run (sample cases) and Submit (every case) state, plus the problems solved this visit. */
export function usePracticeRun(onSubmitted: (problemId: string) => void) {
  const router = useRouter();
  const cacheRef = useRef<RunCache | null>(null);
  const [run, setRun] = useState<PracticeRun>(IDLE);
  const [solved, setSolved] = useState<ReadonlySet<string>>(new Set());

  /** The console state of one problem; another problem's result never shows under it. */
  const runFor = (problemId: string): PracticeRun => (run.problemId === problemId ? run : { ...IDLE, problemId });

  const setTab = (problemId: string, tab: PracticeRun["tab"]) => setRun({ ...runFor(problemId), tab });

  const execute = async (problem: PracticeProblem, kind: PracticeRun["kind"], language: string, code: string) => {
    if (run.running) return;
    const cache = (cacheRef.current ??= new RunCache());
    const earlier = kind === "run" ? cache.get(problem.id, language, code) : undefined;
    if (earlier) {
      setRun({ ...IDLE, problemId: problem.id, tab: "result", result: earlier, cached: true });
      return;
    }
    const started: PracticeRun = { ...IDLE, problemId: problem.id, kind, tab: "result", running: true };
    setRun(started);
    const done = (patch: Partial<PracticeRun>) => setRun({ ...started, running: false, ...patch });
    try {
      if (kind === "run") {
        const res = await withDeadline(runPracticeAction(problem.id, language, code));
        if (res.ok && res.data) cache.set(problem.id, language, code, res.data);
        done(res.ok && res.data ? { result: res.data } : { error: res.error ?? FAILED });
        return;
      }
      const res = await withDeadline(submitPracticeAction(problem.id, language, code));
      if (!res.ok || !res.data) {
        done({ error: res.error ?? FAILED });
        return;
      }
      const { result, verdict, module_completed: completed } = res.data;
      done({ result, verdict });
      onSubmitted(problem.id);
      if (!res.data.solved) return;
      const firstSolve = !problem.solved && !solved.has(problem.id);
      setSolved((prev) => new Set(prev).add(problem.id));
      if (completed && firstSolve) {
        toast.success("All problems solved. Lesson completed.");
        router.refresh();
      }
    } catch {
      done({ error: FAILED });
    }
  };

  return { running: run.running, runFor, setTab, execute, solved };
}
