"use client";

import { useMemo, useState } from "react";
import { useCountdown } from "@nayanjaiswal1/kit/hooks/use-countdown";
import { Check, CheckCircle2, Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { useOptimisticItem, useProgressQueue } from "@/components/paths/progress-sync-context";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { useHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import { answeredItem } from "@/lib/courses/tracker";
import { cn } from "@/lib/utils";

interface ModuleCompleteButtonProps {
  courseId: string;
  moduleId: string;
  initialCompleted: boolean;
  minReadSeconds?: number;
  className?: string;
}

export function minReadSecondsFor(estimatedMinutes: number | null | undefined): number {
  if (!estimatedMinutes || estimatedMinutes <= 0) return 0;
  return Math.min(180, Math.round(estimatedMinutes * 60 * 0.3));
}

export function ModuleCompleteButton({ courseId, moduleId, initialCompleted, minReadSeconds = 0, className }: ModuleCompleteButtonProps) {
  const queue = useProgressQueue();
  const served = useMemo(() => answeredItem(courseId, moduleId, initialCompleted), [courseId, moduleId, initialCompleted]);
  const completed = useOptimisticItem(served).status === "done";
  const { requiredIds, passedIds, labRequired, labCompleted } = useModuleGate();
  const hideChecks = useHideKnowledgeChecks();
  const checkPending = !hideChecks && requiredIds.some((id) => !passedIds.has(id));
  const labPending = labRequired && !labCompleted;
  const [readyAt] = useState(() => (initialCompleted || minReadSeconds <= 0 ? 0 : Date.now() + minReadSeconds * 1000));
  const readSecondsLeft = useCountdown(readyAt);
  const readPending = readSecondsLeft > 0;
  const locked = !completed && (checkPending || labPending || readPending);
  const missing = [
    checkPending && "answer the knowledge check",
    labPending && "complete the attached lab",
    readPending && `read for ${formatWait(readSecondsLeft)} more`,
  ].filter((x): x is string => Boolean(x));
  const lockedReason = missing.length > 0 ? `To finish this lesson, ${missing.join(" and ")}.` : undefined;

  const reasonId = `complete-reason-${moduleId}`;
  const button = (
    <Button
      aria-describedby={locked ? reasonId : undefined}
      aria-disabled={locked || undefined}
      className={cn("h-11 w-full whitespace-normal leading-tight", locked && "cursor-not-allowed text-muted-foreground")}
      size="sm"
      variant={completed ? "outline" : locked ? "secondary" : "default"}
      onClick={(e) => {
        if (e.detail > 1) return;
        if (!locked) queue.enqueue(moduleId, { type: "status", status: completed ? "todo" : "done" });
      }}
    >
      {completed ? (
        <>
          <CheckCircle2 aria-hidden className="mr-2 h-4 w-4" />
          Completed
        </>
      ) : (
        <>
          {locked ? <Lock aria-hidden className="mr-2 h-4 w-4" /> : <Check aria-hidden className="mr-2 h-4 w-4" />}
          Mark as Complete
        </>
      )}
    </Button>
  );

  if (!locked) return <div className={className}>{button}</div>;

  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <Tooltip>
        <TooltipTrigger asChild>{button}</TooltipTrigger>
        <TooltipContent>{lockedReason}</TooltipContent>
      </Tooltip>
      <p className="text-xs leading-snug text-muted-foreground" id={reasonId}>
        {lockedReason}
      </p>
    </div>
  );
}

function formatWait(seconds: number): string {
  if (seconds >= 60) {
    const minutes = Math.ceil(seconds / 60);
    return `${minutes} ${minutes === 1 ? "minute" : "minutes"}`;
  }
  return `${seconds} ${seconds === 1 ? "second" : "seconds"}`;
}
