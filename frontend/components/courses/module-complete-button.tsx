"use client";

import { useMemo } from "react";
import { Check, CheckCircle2, Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useOptimisticItem, useProgressQueue } from "@/components/paths/progress-sync-context";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { useHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import { answeredItem } from "@/lib/courses/tracker";
import { cn } from "@/lib/utils";

interface ModuleCompleteButtonProps {
  courseId: string;
  moduleId: string;
  initialCompleted: boolean;
  className?: string;
}

/** Ticks the lesson through the course's save queue (see CourseProgressProvider): shown at once, saved with the next batch. */
export function ModuleCompleteButton({ courseId, moduleId, initialCompleted, className }: ModuleCompleteButtonProps) {
  const queue = useProgressQueue();
  const served = useMemo(() => answeredItem(courseId, moduleId, initialCompleted), [courseId, moduleId, initialCompleted]);
  const completed = useOptimisticItem(served).status === "done";
  const { requiredIds, passedIds, labRequired, labCompleted } = useModuleGate();
  const hideChecks = useHideKnowledgeChecks();
  const checkPending = !hideChecks && requiredIds.some((id) => !passedIds.has(id));
  const labPending = labRequired && !labCompleted;
  const locked = !completed && (checkPending || labPending);
  const missing = [
    checkPending && "answer the knowledge check",
    labPending && "complete the attached lab",
  ].filter((x): x is string => Boolean(x));
  const lockedReason = missing.length > 0 ? `Please ${missing.join(" and ")} first.` : undefined;

  const button = (
    <Button
      // aria-disabled, not disabled: a locked button stays focusable and hoverable so its tooltip can say why.
      aria-disabled={locked || undefined}
      className={cn("w-full sm:w-fit", locked && "cursor-not-allowed text-muted-foreground", className)}
      size="sm"
      variant={completed ? "outline" : locked ? "secondary" : "default"}
      onClick={() => {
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

  if (!locked) return button;

  return (
    <Tooltip>
      <TooltipTrigger asChild>{button}</TooltipTrigger>
      <TooltipContent>{lockedReason}</TooltipContent>
    </Tooltip>
  );
}
