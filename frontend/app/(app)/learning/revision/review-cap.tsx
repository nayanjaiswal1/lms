"use client";

import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { saveReviewCapAction } from "./actions";

export function ReviewCap({ saved }: { saved: number }) {
  const [value, setValue] = useState(String(saved));
  const saver = useMemo(
    () =>
      new DebouncedSaver<{ cap: number }>(async ({ cap }) => saveReviewCapAction(cap ?? saved), {
        onError: (message) => {
          toast.error(message);
          setValue(String(saved));
        },
      }),
    [saved],
  );
  useEffect(() => saver.flushWhenHidden(), [saver]);

  function change(next: string) {
    setValue(next);
    const cap = Number.parseInt(next, 10);
    if (Number.isInteger(cap)) saver.queue({ cap }, { cap: saved });
  }

  return (
    <div className="flex items-start justify-between gap-3">
      <div className="min-w-0">
        <Label htmlFor="review-cap">Cards per round</Label>
        <p className="text-xs text-muted-foreground">Also the most revision questions Claude plans for you in a day.</p>
      </div>
      <Input
        className="w-20 shrink-0"
        id="review-cap"
        inputMode="numeric"
        max={200}
        min={1}
        type="number"
        value={value}
        onBlur={() => void saver.flush()}
        onChange={(e) => change(e.target.value)}
      />
    </div>
  );
}
