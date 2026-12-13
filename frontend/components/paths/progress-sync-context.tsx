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
  tracked: boolean;
}
const PathCapsContext = createContext<PathCaps>({ tracked: true });

export function usePathCaps(): PathCaps {
  return useContext(PathCapsContext);
}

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

export function useProgressQueue(): SaveQueue {
  const queue = useContext(ProgressSyncContext);
  if (!queue) throw new Error("useProgressQueue must be used inside <ProgressSyncProvider>");
  return queue;
}

function present(queue: SaveQueue, item: PathItem, intervals: number[]): PathItem {
  const answered = queue.confirmedFor(item.topic_tag);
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

export function useOptimisticItem(item: PathItem): PathItem {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version;
    return present(queue, item, intervals);
  }, [queue, item, intervals, version]);
}

export function useOptimisticItems(items: PathItem[]): PathItem[] {
  const queue = useProgressQueue();
  const { intervals } = useRevisionSchedule();
  const version = useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);
  return useMemo(() => {
    void version;
    return items.map((item) => present(queue, item, intervals));
  }, [items, intervals, queue, version]);
}

const noSubscribe = () => () => {};
const noVersion = () => 0;

export function useQueuedStatuses(tags: readonly string[]): ReadonlyMap<string, PathItem["status"]> {
  const queue = useContext(ProgressSyncContext);
  const version = useSyncExternalStore(queue?.subscribe ?? noSubscribe, queue?.getVersion ?? noVersion, noVersion);
  return useMemo(() => {
    void version;
    const out = new Map<string, PathItem["status"]>();
    if (!queue) return out;
    for (const tag of tags) {
      const last = queue.opsFor(tag).findLast((op) => op.type === "status");
      const status = last?.type === "status" ? last.status : queue.confirmedFor(tag)?.status;
      if (status) out.set(tag, status);
    }
    return out;
  }, [queue, tags, version]);
}
