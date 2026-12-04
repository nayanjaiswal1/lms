"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import { setEventStatusAction } from "@/app/(app)/learning/subjects/actions";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { isEventStatus, STATUS_LABEL, statusChoices, type EventStatus as Status } from "@/lib/learning/timeline";

interface EventStatusProps {
  id: string;
  at: string;
  kind: string | undefined;
  status: Status;
}

export function EventStatus({ id, at, kind, status: initial }: EventStatusProps) {
  const [status, setStatus] = useState(initial);
  const [saver] = useState(() => {
    const held = { id, status: initial };
    return new DebouncedSaver<{ status: Status }>(
      async ({ status: next }) => {
        const result = await setEventStatusAction({ id: held.id, at, status: next ?? held.status });
        if (result.ok) Object.assign(held, { id: result.id ?? held.id, status: next ?? held.status });
        return result;
      },
      {
        onError: (message) => {
          toast.error(message);
          setStatus(held.status);
        },
      },
    );
  });
  useEffect(() => saver.flushWhenHidden(), [saver]);

  function change(next: string) {
    if (!isEventStatus(next)) return;
    setStatus(next);
    saver.queue({ status: next }, { status: initial });
  }

  return (
    <Select onValueChange={change} value={status}>
      <SelectTrigger aria-label="Status" className="touch-target w-full sm:w-36" onBlur={() => void saver.flush()}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {statusChoices(kind).map((s) => (
          <SelectItem key={s} value={s}>
            {STATUS_LABEL[s]}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
