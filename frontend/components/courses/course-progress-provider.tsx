"use client";

import { useCallback, useEffect, useRef, type ReactNode } from "react";
import { ProgressSyncProvider } from "@/components/paths/progress-sync-context";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { showRewardToasts } from "@/components/shared/reward-toast";
import { saveCourseProgressAction } from "@/lib/courses/actions";
import { useHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import { answeredItem, lastChanges } from "@/lib/courses/tracker";
import type { SendBatch } from "@/lib/paths/save-queue";

// A course has no revision steps: the status ops it queues never read the schedule.
const NO_INTERVALS: number[] = [];

/**
 * The course's one save queue: the overview's ticks and the lesson's "Mark as Complete" both queue into it, so a burst
 * of changes is one debounced request and the page shows each result at once (see ProgressSyncProvider).
 */
export function CourseProgressProvider({ courseId, slug, children }: { courseId: string; slug: string; children: ReactNode }) {
  // read at send time so a changed preference does not rebuild the queue (and drop what it still holds)
  const skipChecks = useRef(false);
  const answeredSkipChecks = useHideKnowledgeChecks();
  useEffect(() => {
    skipChecks.current = answeredSkipChecks;
  }, [answeredSkipChecks]);

  const send = useCallback<SendBatch>(
    async (updates) => {
      const changes = lastChanges(updates);
      const result = await saveCourseProgressAction(slug, changes, skipChecks.current);
      if (!result.ok) return { ok: false, error: result.error };
      result.data?.rewards.forEach(showRewardToasts);
      return { ok: true, items: changes.map((c) => answeredItem(courseId, c.moduleId, c.completed)) };
    },
    [courseId, slug],
  );
  return (
    <RevisionScheduleProvider intervals={NO_INTERVALS} pathId={courseId}>
      <ProgressSyncProvider send={send}>{children}</ProgressSyncProvider>
    </RevisionScheduleProvider>
  );
}
