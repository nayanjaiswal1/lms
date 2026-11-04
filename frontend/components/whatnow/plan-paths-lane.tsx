"use client";

import { useMemo, useState, useSyncExternalStore } from "react";
import { toast } from "sonner";
import { TodayRow } from "@/components/paths/today-row";
import { LEARNING_COPY } from "@/lib/constants";
import { bulkProgressAction } from "@/lib/paths/actions";
import { SaveQueue } from "@/lib/paths/save-queue";
import type { PlanItem, TodayResponse } from "@/lib/server/paths";

// the queue is keyed by one string, so a row is "<pathId>:<topicTag>" and the batch is split per path on send
const KEY_SEPARATOR = ":";

// the backend flattens notes one line per block, so a newline means a richer note than the one-line box may edit
const noteLine = (item: PlanItem) => (item.notes?.includes("\n") ? null : (item.notes ?? ""));

/** "From your paths": today's planned items across every path, ticked through the same save queue as the path page. */
export function PlanPathsLane({ today }: { today: TodayResponse | null }) {
  const [overrides, setOverrides] = useState<Record<string, boolean>>({});
  const queue = useMemo(
    () =>
      new SaveQueue(
        async (updates) => {
          const byPath = new Map<string, typeof updates>();
          for (const { topic_tag, ops } of updates) {
            const at = topic_tag.indexOf(KEY_SEPARATOR);
            const pathId = topic_tag.slice(0, at);
            byPath.set(pathId, [...(byPath.get(pathId) ?? []), { topic_tag: topic_tag.slice(at + 1), ops }]);
          }
          const results = await Promise.all([...byPath].map(([pathId, batch]) => bulkProgressAction(pathId, batch)));
          const failed = results.find((r) => !r.ok);
          return { ok: !failed, error: failed?.error };
        },
        {
          onError: (message) => {
            setOverrides({});
            toast.error(message || LEARNING_COPY.tickFailed);
          },
        },
      ),
    [],
  );
  // subscribing also makes the queue send on tab hide and on leaving the page
  useSyncExternalStore(queue.subscribe, queue.getVersion, () => 0);

  const rows = (today?.paths ?? []).flatMap((path) => [
    ...path.today.map((item) => ({ item, path, carried: false })),
    ...path.carried_over.map((item) => ({ item, path, carried: true })),
  ]);
  if (rows.length === 0) {
    return (
      <section aria-label={LEARNING_COPY.fromPaths} className="card-base flex flex-col gap-2 p-4">
        <h2 className="section-title text-base">{LEARNING_COPY.fromPaths}</h2>
        <p className="text-sm text-muted-foreground">{LEARNING_COPY.fromPathsEmpty}</p>
      </section>
    );
  }

  return (
    <section aria-label={LEARNING_COPY.fromPaths} className="card-base flex flex-col gap-3 p-4">
      <h2 className="section-title text-base">{LEARNING_COPY.fromPaths}</h2>
      <ul className="flex flex-col gap-3">
        {rows.map(({ item, carried, path }) => {
          const key = `${path.path_id}${KEY_SEPARATOR}${item.topic_tag}`;
          const done = overrides[key] ?? item.done;
          return (
            <TodayRow
              key={item.item_id}
              carriedOver={carried}
              context={path.path_title}
              cue={item.cue}
              done={done}
              line={noteLine(item)}
              minutes={item.estimated_minutes}
              rowId={`lane-${item.item_id}`}
              skill={item.skill}
              title={item.title}
              topicTag={item.topic_tag}
              onToggle={(next) => {
                setOverrides((prev) => ({ ...prev, [key]: next }));
                queue.enqueue(key, { type: "status", status: next ? "done" : "todo" });
              }}
            />
          );
        })}
      </ul>
    </section>
  );
}
