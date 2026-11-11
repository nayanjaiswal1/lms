"use client";

import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from "react";
import { toast } from "sonner";
import { useGuest } from "@/components/paths/guest-context";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { bulkProgressAction } from "@/lib/paths/actions";
import { applyOps } from "@/lib/paths/progress-ops";
import { SaveQueue, type SendBatch } from "@/lib/paths/save-queue";
import type { PathItem } from "@/lib/server/paths";

const ProgressSyncContext = createContext<SaveQueue | null>(null);

interface PathCaps {
  /** The progress is on the user's account: stars, revision and notes work. Otherwise it is kept in this browser. */
  tracked: boolean;
}
const PathCapsContext = createContext<PathCaps>({ tracked: true });

/** What the visitor can do on this path page (see PathCaps). */
export function usePathCaps(): PathCaps {
  return useContext(PathCapsContext);
}

// One save queue per path page: every status, star and revision change made on it is collected here and saved
// as a single debounced request, while the page already shows the result (see useOptimisticItem).
// `send` swaps the request (a course saves its module ticks through its own action); it must be a stable reference.
export function ProgressSyncProvider({ children, send }: { children: ReactNode; send?: SendBatch }) {
  const { pathId } = useRevisionSchedule();
  const queue = useMemo(
    () =>
      new SaveQueue(
        send ??
          (async (updates) => {
            const result = await bulkProgressAction(pathId, updates);
            return { ok: Boolean(result.ok), error: result.error, items: result.ok ? result.data?.items : undefined };
          }),
        { onError: (message) => toast.error(message) },
      ),
    [pathId, send],
  );
  return <ProgressSyncContext.Provider value={queue}>{children}</ProgressSyncContext.Provider>;
}

/**
 * The same queue for a path the visitor does not track (signed out, or just looking): changes land in this browser's
 * GuestStore instead of the account, so every row, table and map works unchanged. `children` gets the items with the
 * browser's ticks laid over them.
 */
export function GuestProgressProvider({ items, children }: { items: PathItem[]; children: (items: PathItem[]) => ReactNode }) {
  const { store, state } = useGuest();
  const queue = useMemo(
    () =>
      new SaveQueue(
        async (updates) => {
          for (const { topic_tag, ops } of updates) {
            const last = ops.findLast((op) => op.type === "status");
            if (last) store.setDone(topic_tag, last.status === "done");
          }
          return { ok: true };
        },
        { delayMs: 50, maxWaitMs: 200 },
      ),
    [store],
  );
  const ticked = useMemo(
    () => items.map((item) => ({ ...item, status: state.done.has(item.topic_tag) ? ("done" as const) : ("todo" as const) })),
    [items, state.done],
  );
  return (
    <PathCapsContext.Provider value={{ tracked: false }}>
      <ProgressSyncContext.Provider value={queue}>{children(ticked)}</ProgressSyncContext.Provider>
    </PathCapsContext.Provider>
  );
}

/** The path's save queue: `enqueue(topicTag, op)` queues a change and the page shows it at once. */
export function useProgressQueue(): SaveQueue {
  const queue = useContext(ProgressSyncContext);
  if (!queue) throw new Error("useProgressQueue must be used inside <ProgressSyncProvider>");
  return queue;
}

/** The page's data for a problem, with the server's last answer and the still-queued changes laid over it. */
function present(queue: SaveQueue, item: PathItem, intervals: number[]): PathItem {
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
        solved_elsewhere: answered.solved_elsewhere,
      }
    : item;
  const ops = queue.opsFor(item.topic_tag);
  return ops.length > 0 ? applyOps(base, ops, intervals) : base;
}

/** The problem as it will look once its queued changes are saved (and never a step behind its last save). */
export function useOptimisticItem(item: PathItem): PathItem {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version; // changes whenever any problem's queued or confirmed state does
    return present(queue, item, intervals);
  }, [queue, item, intervals, version]);
}

/** Many problems at once (the table): each one as `useOptimisticItem` would show it. */
export function useOptimisticItems(items: PathItem[]): PathItem[] {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version; // changes whenever any problem's queued or confirmed state does
    return items.map((item) => present(queue, item, intervals));
  }, [items, intervals, queue, version]);
}
