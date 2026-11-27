"use client";

import { useState } from "react";
import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { savePracticeBookmarksAction } from "@/lib/courses/practice-actions";
import type { PracticeProblem } from "@/lib/courses/practice-types";

const saver = new DebouncedSaver<Record<string, boolean>>(savePracticeBookmarksAction, {
  onError: (message) => toast.error(`${message} Reload to see which bookmarks were saved.`),
});
if (typeof document !== "undefined") saver.flushWhenHidden();

/** Bookmarked problems: toggled at once, saved in one batched request. */
export function usePracticeBookmarks(problems: PracticeProblem[]) {
  const [changed, setChanged] = useState<Record<string, boolean>>({});
  const saved = Object.fromEntries(problems.map((p) => [p.id, p.bookmarked]));
  const current = { ...saved, ...changed };
  const toggle = (problemId: string) => {
    const next = !current[problemId];
    setChanged((prev) => ({ ...prev, [problemId]: next }));
    saver.queue({ [problemId]: next }, saved);
  };
  const bookmarkedIds = new Set(Object.keys(current).filter((id) => current[id]));
  return { bookmarkedIds, toggle };
}
