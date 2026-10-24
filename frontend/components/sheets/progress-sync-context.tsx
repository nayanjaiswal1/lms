"use client";

import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from "react";
import { toast } from "sonner";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import { bulkProgressAction } from "@/lib/sheets/actions";
import { applyOps } from "@/lib/sheets/progress-ops";
import { SaveQueue } from "@/lib/sheets/save-queue";
import type { SheetItem } from "@/lib/server/sheets";

const ProgressSyncContext = createContext<SaveQueue | null>(null);

// One save queue per sheet page: every status, star and revision change made on it is collected here and saved
// as a single debounced request, while the page already shows the result (see useOptimisticItem).
export function ProgressSyncProvider({ children }: { children: ReactNode }) {
  const { sheetId } = useRevisionSchedule();
  const queue = useMemo(
    () =>
      new SaveQueue(
        async (updates) => {
          const result = await bulkProgressAction(sheetId, updates);
          return { ok: Boolean(result.ok), error: result.error, items: result.ok ? result.data?.items : undefined };
        },
        { onError: (message) => toast.error(message) },
      ),
    [sheetId],
  );
  return <ProgressSyncContext.Provider value={queue}>{children}</ProgressSyncContext.Provider>;
}

/** The sheet's save queue: `enqueue(topicTag, op)` queues a change and the page shows it at once. */
export function useProgressQueue(): SaveQueue {
  const queue = useContext(ProgressSyncContext);
  if (!queue) throw new Error("useProgressQueue must be used inside <ProgressSyncProvider>");
  return queue;
}

/** The page's data for a problem, with the server's last answer and the still-queued changes laid over it. */
function present(queue: SaveQueue, item: SheetItem, intervals: number[]): SheetItem {
  const answered = queue.confirmedFor(item.topic_tag);
  // only the progress fields: the answer does not carry the problem's title, category and the rest
  const base = answered
    ? {
        ...item,
        status: answered.status,
        solved_at: answered.solved_at,
        revision_at: answered.revision_at,
        review_count: answered.review_count,
        reviews: answered.reviews,
        is_starred: answered.is_starred,
        no_revision: answered.no_revision,
      }
    : item;
  const ops = queue.opsFor(item.topic_tag);
  return ops.length > 0 ? applyOps(base, ops, intervals) : base;
}

/** The problem as it will look once its queued changes are saved (and never a step behind its last save). */
export function useOptimisticItem(item: SheetItem): SheetItem {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version; // changes whenever any problem's queued or confirmed state does
    return present(queue, item, intervals);
  }, [queue, item, intervals, version]);
}

/** Many problems at once (the table): each one as `useOptimisticItem` would show it. */
export function useOptimisticItems(items: SheetItem[]): SheetItem[] {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version; // changes whenever any problem's queued or confirmed state does
    return items.map((item) => present(queue, item, intervals));
  }, [items, intervals, queue, version]);
}
