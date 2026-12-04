"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";
import { RemindTimeControl } from "@/components/paths/remind-time-control";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { PATH_PLAN_COPY } from "@/lib/constants";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { startPathAction } from "@/lib/paths/actions";
import { toIsoDate } from "@/lib/paths/plan";
import { useToday } from "@/lib/paths/use-today";

interface StartDateControlProps {
  pathId: string;
  /** The saved "Day 1" (YYYY-MM-DD), null until chosen. */
  startedOn: string | null;
  /** The saved daily reminder time (HH:MM), null when off. */
  remindTime: string | null;
}

/** "Day 1 starts" for a path the viewer follows: a pick shows at once and saves as one debounced request. */
export function StartDateControl({ pathId, startedOn, remindTime }: StartDateControlProps) {
  const [value, setValue] = useState(startedOn ?? "");
  const today = useToday();

  const saver = useMemo(
    () =>
      new DebouncedSaver<{ started_on: string }>(
        async ({ started_on }) => {
          if (!started_on) return { ok: true };
          const result = await startPathAction(pathId, started_on);
          return { ok: Boolean(result.ok), error: result.error };
        },
        {
          onError: (message) => {
            toast.error(message || PATH_PLAN_COPY.startSaveFailed);
            setValue(startedOn ?? "");
          },
        },
      ),
    [pathId, startedOn],
  );

  function pick(next: string) {
    setValue(next);
    if (next) saver.queue({ started_on: next }, { started_on: startedOn ?? "" });
  }

  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border border-border bg-muted/40 px-3 py-2">
      <Label className="text-sm" htmlFor={`start-${pathId}`}>
        {PATH_PLAN_COPY.startsLabel}
      </Label>
      <Input
        className="w-auto"
        id={`start-${pathId}`}
        type="date"
        value={value}
        onBlur={() => void saver.flush()}
        onChange={(e) => pick(e.target.value)}
      />
      <Button disabled={!today} size="sm" type="button" variant="outline" onClick={() => today && pick(toIsoDate(today))}>
        {PATH_PLAN_COPY.restart}
      </Button>
      <RemindTimeControl pathId={pathId} remindTime={remindTime} />
    </div>
  );
}
