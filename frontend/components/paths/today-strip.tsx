"use client";

import { useCallback, useTransition } from "react";
import { toast } from "sonner";
import { AutosaveField } from "@/components/paths/autosave-field";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { TodayRow } from "@/components/paths/today-row";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { LEARNING_COPY, LEARNING_LIMITS } from "@/lib/constants";
import { moveOnAction, saveDailyLogAction } from "@/lib/paths/actions";
import { activeDays, overloadedDays, plainNote } from "@/lib/paths/learning";
import { toIsoDate } from "@/lib/paths/plan";
import { useToday } from "@/lib/paths/use-today";
import type { PathItem } from "@/lib/server/paths";

interface TodayStripProps {
  pathId: string;
  /** The server's current day (1-based); it waits on an unfinished day. */
  currentDay: number;
  /** The path is waiting on currentDay (server `paused_since` is set). */
  paused: boolean;
  /** Today's saved log text. */
  initialLog: string;
  /** The items as the page shows them right now (queued ticks applied). */
  items: PathItem[];
  /** The owner is editing the plan: warn about days that are too full. */
  authoring: boolean;
}

/** Today's slice of a planned path: what to do, a tick and a recall line each, a log, and a gentle catch-up. */
export function TodayStrip({ pathId, currentDay, paused, initialLog, items, authoring }: TodayStripProps) {
  const today = useToday();
  const queue = useProgressQueue();
  const todayIso = today ? toIsoDate(today) : "";
  const [moving, startMoving] = useTransition();
  const saveLog = useCallback((text: string) => saveDailyLogAction(pathId, todayIso, text), [pathId, todayIso]);
  if (!today) return null;

  // the server owns which day is current: its items are due today, earlier open ones are carried over
  const due = items
    .filter((i) => (i.day_offset === currentDay - 1 && i.due_on && i.due_on <= todayIso) || (typeof i.day_offset === "number" && i.day_offset < currentDay - 1 && i.status !== "done"))
    .sort((a, b) => (a.day_offset ?? 0) - (b.day_offset ?? 0));
  const minutes = due.reduce((sum, i) => sum + (i.estimated_minutes ?? 0), 0);
  const overloaded = authoring ? overloadedDays(items) : [];

  function moveOn() {
    startMoving(async () => {
      const result = await moveOnAction(pathId);
      if (!result.ok) toast.error(result.error ?? LEARNING_COPY.moveOnFailed);
    });
  }

  return (
    <section aria-label={LEARNING_COPY.todayTitle} className="card-base flex flex-col gap-4 p-4">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h2 className="section-title text-base">{LEARNING_COPY.todayTitle}</h2>
        <p className="text-xs text-muted-foreground">
          {minutes > 0 && `${LEARNING_COPY.totalToday(minutes)} · `}
          {LEARNING_COPY.activeDays(activeDays(items, today), LEARNING_LIMITS.activityWindowDays)}
        </p>
      </div>

      {due.length === 0 ? (
        <p className="text-sm text-muted-foreground">{LEARNING_COPY.todayEmpty}</p>
      ) : (
        <ul className="flex flex-col gap-3">
          {due.map((item) => (
            <TodayRow
              key={item.id}
              carriedOver={(item.day_offset ?? 0) < currentDay - 1}
              cue={item.cue_text}
              done={item.status === "done"}
              minutes={item.estimated_minutes}
              line={plainNote(item.notes)}
              rowId={`today-${item.id}`}
              skill={typeof item.metadata?.skill === "string" ? item.metadata.skill : null}
              title={item.title}
              topicTag={item.topic_tag}
              onToggle={(done) => queue.enqueue(item.topic_tag, { type: "status", status: done ? "done" : "todo" })}
            />
          ))}
        </ul>
      )}

      <AutosaveField
        failMessage={LEARNING_COPY.logSaveFailed}
        id={`log-${pathId}`}
        initial={initialLog}
        label={LEARNING_COPY.logLabel}
        placeholder={LEARNING_COPY.logPlaceholder}
        save={saveLog}
      />

      {paused && (
        <div className="flex flex-wrap items-center gap-3 rounded-md bg-muted/50 px-3 py-2 text-sm">
          <span className="min-w-0 flex-1">{LEARNING_COPY.paused(currentDay)}</span>
          <Button disabled={moving} size="sm" type="button" variant="outline" onClick={moveOn}>
            {LEARNING_COPY.moveOn(currentDay + 1)}
          </Button>
        </div>
      )}
      {overloaded.length > 0 && (
        <output className="block rounded-md bg-muted/50 px-3 py-2 text-sm text-muted-foreground">
          {LEARNING_COPY.overloaded(overloaded.map((d) => `Day ${d.day} (${d.minutes} min)`).join(", "))}
        </output>
      )}
    </section>
  );
}
