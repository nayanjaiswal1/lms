"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { DebouncedSaver } from "@/lib/debounced-saver";
import type { ActionResult } from "@/lib/server/api";

interface AutosaveFieldProps {
  id: string;
  label: string;
  placeholder: string;
  initial: string;
  failMessage: string;
  /** Must be a stable reference (useCallback): a new one restarts the saver. */
  save: (text: string) => Promise<ActionResult<unknown>>;
  rows?: number;
}

/** A free-text box that saves itself: typing is debounced into one request, blur sends it at once. */
export function AutosaveField({ id, label, placeholder, initial, failMessage, save, rows = 2 }: AutosaveFieldProps) {
  const [text, setText] = useState(initial);
  const saver = useMemo(
    () =>
      new DebouncedSaver<{ text: string }>(
        async ({ text: next }) => {
          const result = await save(next ?? "");
          return { ok: Boolean(result.ok), error: result.error };
        },
        { delayMs: 800, onError: (message) => toast.error(message || failMessage) },
      ),
    [save, failMessage],
  );

  function change(next: string) {
    setText(next);
    saver.queue({ text: next }, { text: initial });
  }

  return (
    <div className="flex flex-col gap-1.5">
      <Label className="text-xs text-muted-foreground" htmlFor={id}>
        {label}
      </Label>
      <Textarea id={id} placeholder={placeholder} rows={rows} value={text} onBlur={() => void saver.flush()} onChange={(e) => change(e.target.value)} />
    </div>
  );
}
