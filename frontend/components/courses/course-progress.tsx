"use client";

import { CheckCircle2, Clock } from "lucide-react";
import { ProgressRing } from "@/components/shared/progress-ring";
import { formatMinutes } from "@/lib/courses/tracker";

interface CourseProgressProps {
  done: number;
  total: number;
  minutesLeft: number;
}

/** The learner's progress: the ring with its percentage, the count in words, and the time left. */
export function CourseProgress({ done, total, minutesLeft }: CourseProgressProps) {
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  const finished = total > 0 && done === total;
  return (
    <section aria-label="Your progress" className="flex items-center gap-4 p-5">
      <div className="relative flex shrink-0 items-center justify-center">
        <ProgressRing className="stroke-success" pct={pct} size={56} />
        <span aria-hidden className="absolute text-xs font-bold tabular-nums">
          {pct}%
        </span>
      </div>
      <div className="flex min-w-0 flex-col gap-1">
        <p className="text-sm font-semibold tabular-nums">
          {done}
          <span className="font-normal text-muted-foreground"> of {total} lessons done</span>
        </p>
        {finished ? (
          <p className="flex items-center gap-1.5 text-xs text-success">
            <CheckCircle2 aria-hidden className="h-3.5 w-3.5" />
            Every lesson finished
          </p>
        ) : (
          minutesLeft > 0 && (
            <p className="flex items-center gap-1.5 text-xs tabular-nums text-muted-foreground">
              <Clock aria-hidden className="h-3.5 w-3.5" />
              {formatMinutes(minutesLeft)} left
            </p>
          )
        )}
      </div>
    </section>
  );
}
