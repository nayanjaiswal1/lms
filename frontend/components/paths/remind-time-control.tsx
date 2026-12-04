"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { PATH_PLAN_COPY } from "@/lib/constants";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { remindPathAction } from "@/lib/paths/actions";

interface RemindTimeControlProps {
  pathId: string;
  /** The saved daily reminder time (HH:MM), null when off. */
  remindTime: string | null;
}

/** "Remind me at" a local time of day; "" means off. A pick shows at once and saves as one debounced request. */
export function RemindTimeControl({ pathId, remindTime }: RemindTimeControlProps) {
  const [value, setValue] = useState(remindTime ?? "");

  const saver = useMemo(
    () =>
      new DebouncedSaver<{ remind_time: string }>(
        async ({ remind_time }) => {
          const result = await remindPathAction(pathId, remind_time || null);
          return { ok: Boolean(result.ok), error: result.error };
        },
        {
          onError: (message) => {
            toast.error(message || PATH_PLAN_COPY.remindSaveFailed);
            setValue(remindTime ?? "");
          },
        },
      ),
    [pathId, remindTime],
  );

  function pick(next: string) {
    setValue(next);
    saver.queue({ remind_time: next }, { remind_time: remindTime ?? "" });
  }

  return (
    <>
      <Label className="text-sm" htmlFor={`remind-${pathId}`}>
        {PATH_PLAN_COPY.remindLabel}
      </Label>
      <Input
        className="w-auto"
        id={`remind-${pathId}`}
        type="time"
        value={value}
        onBlur={() => void saver.flush()}
        onChange={(e) => pick(e.target.value)}
      />
      {value && (
        <Button size="sm" type="button" variant="ghost" onClick={() => pick("")}>
          {PATH_PLAN_COPY.remindClear}
        </Button>
      )}
    </>
  );
}
