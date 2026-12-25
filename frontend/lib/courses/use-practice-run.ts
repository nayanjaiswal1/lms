"use client";

import { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import type { RunResult } from "@/lib/assessments/types";
import type { ActionResult } from "@/lib/server/api";
import { RunCache } from "@/lib/courses/run-cache";
import { runPracticeAction, submitPracticeAction } from "@/lib/courses/practice-actions";
import type { PracticeProblem, PracticeStanding, PracticeVerdict } from "@/lib/courses/practice-types";

export interface PracticeRun {
  problemId: string;
  kind: "run" | "submit";
  tab: "testcase" | "result";
  running: boolean;
  result: RunResult | null;
  verdict: PracticeVerdict | null;
  error: string | null;
  cached: boolean;
  standing: PracticeStanding | null;
  points: number;
}

const IDLE: PracticeRun = { problemId: "", kind: "run", tab: "testcase", running: false, result: null, verdict: null, error: null, cached: false, standing: null, points: 0 };
const FAILED = "Could not run your code. Try again.";
const REPLY_DEADLINE_MS = 45_000;
const NO_REPLY = "No reply after 45 seconds. Check Submissions before submitting again, and reload the page if this keeps happening.";

function withDeadline<T>(reply: Promise<ActionResult<T>>): Promise<ActionResult<T>> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const deadline = new Promise<ActionResult<T>>((resolve) => {
    timer = setTimeout(() => resolve({ error: NO_REPLY }), REPLY_DEADLINE_MS);
  });
  return Promise.race([reply, deadline]).finally(() => clearTimeout(timer));
}

export function usePracticeRun(onSubmitted: (problemId: string) => void, contestId?: string) {
  const router = useRouter();
  const cacheRef = useRef<RunCache | null>(null);
  const [run, setRun] = useState<PracticeRun>(IDLE);
  const [solved, setSolved] = useState<ReadonlySet<string>>(new Set());
  const [submitted, setSubmitted] = useState<ReadonlyMap<string, number>>(new Map());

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
        const res = await withDeadline(runPracticeAction(problem.id, language, code, contestId));
        if (res.ok && res.data) cache.set(problem.id, language, code, res.data);
        done(res.ok && res.data ? { result: res.data } : { error: res.error ?? FAILED });
        return;
      }
      const res = await withDeadline(submitPracticeAction(problem.id, language, code, contestId));
      if (!res.ok || !res.data) {
        done({ error: res.error ?? FAILED });
        return;
      }
      const { result, verdict, module_completed: completed, standing, points_earned: points } = res.data;
      done({ result, verdict, standing: standing ?? null, points });
      setSubmitted((prev) => new Map(prev).set(problem.id, (prev.get(problem.id) ?? 0) + 1));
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

  return { running: run.running, runFor, setTab, execute, solved, submitted };
}
