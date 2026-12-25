"use client";

import { useState } from "react";
import { toast } from "sonner";
import { CalendarClock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { replanPathAction } from "@/lib/paths/actions";
import type { LearningPath } from "@/lib/server/paths";

const COPY = {
  behind: "You're behind schedule",
  ahead: "You're ahead of schedule",
  button: "Re-plan remaining work",
  pending: "Re-planning…",
  success: "Path re-planned around your pace.",
  failure: "Couldn't re-plan this path.",
} as const;

export function ReplanBanner({ path }: { path: LearningPath }) {
  const [pending, setPending] = useState(false);

  async function handleClick() {
    setPending(true);
    const result = await replanPathAction(path.id);
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? COPY.failure);
      return;
    }
    toast.success(COPY.success);
  }

  return (
    <output
      className="flex flex-col gap-3 rounded-md border border-warning/40 bg-warning/10 p-4 sm:flex-row sm:items-center sm:justify-between"
    >
      <div className="flex items-start gap-3">
        <CalendarClock aria-hidden className="mt-0.5 h-5 w-5 text-warning" />
        <div>
          <p className="font-medium text-foreground">{path.is_ahead ? COPY.ahead : COPY.behind}</p>
          <p className="text-sm text-muted-foreground">
            {Math.round((path.progress_pct ?? 0))}% done, {Math.round((path.expected_pct ?? 0))}% of the timeline used.
          </p>
        </div>
      </div>
      <Button className="touch-target" disabled={pending} size="sm" onClick={handleClick}>
        {pending ? COPY.pending : COPY.button}
      </Button>
    </output>
  );
}
