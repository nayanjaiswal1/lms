"use client";

import { useRef, useState } from "react";
import { listPracticeSubmissionsAction } from "@/lib/courses/practice-actions";
import type { PracticeSubmission } from "@/lib/courses/practice-types";

export interface PracticeHistory {
  problemId: string;
  items: PracticeSubmission[] | null;
  error: string | null;
}

export function usePracticeHistory(contestId?: string) {
  const [history, setHistory] = useState<PracticeHistory>({ problemId: "", items: null, error: null });
  const latest = useRef("");

  const load = async (problemId: string) => {
    latest.current = problemId;
    setHistory((prev) => (prev.problemId === problemId ? { ...prev, error: null } : { problemId, items: null, error: null }));
    const res = await listPracticeSubmissionsAction(problemId, contestId).catch(() => null);
    if (latest.current !== problemId) return;
    setHistory(
      res?.ok && res.data
        ? { problemId, items: res.data, error: null }
        : { problemId, items: null, error: res?.error ?? "Couldn't load your submissions." },
    );
  };

  return { history, load };
}
