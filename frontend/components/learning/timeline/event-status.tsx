"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import { setEventStatusAction } from "@/app/(app)/learning/subjects/actions";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { isEventStatus, STATUS_LABEL, statusChoices, type EventStatus as Status } from "@/lib/learning/timeline";

interface EventStatusProps {
  id: string;
  /** Start of this occurrence (RFC 3339); picks the occurrence of a recurring series. */
  at: string;
  kind: string | undefined;
  status: Status;
}

/** Picks the outcome of one event: shown at once, sent in one debounced request, rolled back on failure. */
export function EventStatus({ id, at, kind, status: initial }: EventStatusProps) {
  const [status, setStatus] = useState(initial);
  const [saver] = useState(() => {
    // The server's id (a detached occurrence gets a new one) and the last status it confirmed.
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
