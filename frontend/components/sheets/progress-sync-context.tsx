"use client";

import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from "react";
import { toast } from "sonner";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import { bulkProgressAction } from "@/lib/sheets/actions";
import { applyOps, type ProgressOp } from "@/lib/sheets/progress-ops";
import { SaveQueue } from "@/lib/sheets/save-queue";
import type { SheetItem } from "@/lib/server/sheets";

const ProgressSyncContext = createContext<SaveQueue | null>(null);

const NO_OPS: readonly ProgressOp[] = [];

// One save queue per sheet page: every status, star and revision change made on it is collected here and saved
// as a single debounced request, while the page already shows the result (see useOptimisticItem).
export function ProgressSyncProvider({ children }: { children: ReactNode }) {
  const { sheetId } = useRevisionSchedule();
  const queue = useMemo(
    () =>
      new SaveQueue(
        async (updates) => {
          const result = await bulkProgressAction(sheetId, updates);
          return { ok: Boolean(result.ok), error: result.error };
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

/** The problem as it will look once its queued changes are saved. */
export function useOptimisticItem(item: SheetItem): SheetItem {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const ops = useSyncExternalStore(
    queue.subscribe,
    () => queue.opsFor(item.topic_tag),
    () => NO_OPS,
  );
  return useMemo(() => (ops.length > 0 ? applyOps(item, ops, intervals) : item), [item, ops, intervals]);
}

/** Many problems at once (the table): each one with its queued changes applied. */
export function useOptimisticItems(items: SheetItem[]): SheetItem[] {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version; // changes whenever any problem's queued changes do, which is what makes this recompute
    return items.map((item) => {
      const ops = queue.opsFor(item.topic_tag);
      return ops.length > 0 ? applyOps(item, ops, intervals) : item;
    });
  }, [items, intervals, queue, version]);
}
