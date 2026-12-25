"use client";

import { useMemo, useState, useSyncExternalStore } from "react";
import { useCountdown } from "@nayanjaiswal1/kit/hooks/use-countdown";
import { Check, CheckCircle2, Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { useOptimisticItem, useProgressQueue } from "@/components/paths/progress-sync-context";
import { useModuleGate } from "@/components/courses/module-gate-provider";
import { useHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import { answeredItem } from "@/lib/courses/tracker";
import type { Translate } from "@/lib/i18n/translate";
import { cn } from "@/lib/utils";
import { isDone } from "@/lib/paths/status";
import { useI18n } from "@/lib/i18n/context";

interface ModuleCompleteButtonProps {
  courseId: string;
  moduleId: string;
  initialCompleted: boolean;
  minReadSeconds?: number;
  className?: string;
}

export function ModuleCompleteButton({ courseId, moduleId, initialCompleted, minReadSeconds = 0, className }: ModuleCompleteButtonProps) {
  const { t, plural } = useI18n();
  const queue = useProgressQueue();
  const served = useMemo(() => answeredItem(courseId, moduleId, initialCompleted), [courseId, moduleId, initialCompleted]);
  const completed = isDone(useOptimisticItem(served).status);
  const { requiredIds, passedIds, labRequired, labCompleted } = useModuleGate();
  const hideChecks = useHideKnowledgeChecks();
  const checkPending = !hideChecks && requiredIds.some((id) => !passedIds.has(id));
  const labPending = labRequired && !labCompleted;
  const [readyAt] = useState(() => (initialCompleted || minReadSeconds <= 0 ? 0 : Date.now() + minReadSeconds * 1000));
  const hydrated = useSyncExternalStore(subscribeNever, () => true, () => false);
  const countdown = useCountdown(readyAt);
  const readSecondsLeft = hydrated ? countdown : readyAt > 0 ? minReadSeconds : 0;
  const readPending = readSecondsLeft > 0 && (hideChecks || requiredIds.length === 0);
  const locked = !completed && (checkPending || labPending || readPending);
  const missing = [
    checkPending && t("answer the knowledge check"),
    labPending && t("complete the attached lab"),
    readPending && t("read for {time} more", { time: formatWait(readSecondsLeft, plural) }),
  ].filter((x): x is string => Boolean(x));
  const lockedReason = missing.length > 0 ? t("To finish this lesson, {steps}.", { steps: missing.join(` ${t("and")} `) }) : undefined;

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
        if (!locked) queue.enqueue(moduleId, { type: "status", status: completed ? "new" : "known" });
      }}
    >
      {completed ? (
        <>
          <CheckCircle2 aria-hidden className="me-2 h-4 w-4" />
          {t("Completed")}
        </>
      ) : (
        <>
          {locked ? <Lock aria-hidden className="me-2 h-4 w-4" /> : <Check aria-hidden className="me-2 h-4 w-4" />}
          {t("Mark as complete")}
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

function subscribeNever(): () => void {
  return () => {};
}

function formatWait(seconds: number, plural: Translate["plural"]): string {
  if (seconds >= 60) return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
  return plural({ one: "{count} second", other: "{count} seconds" }, seconds);
}
