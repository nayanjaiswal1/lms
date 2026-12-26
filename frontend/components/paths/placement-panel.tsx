"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { setAdaptiveAction, skipTopicsAction, startPlacementAction } from "@/lib/adaptive/actions";
import type { PlacementQuestion, PlacementStatus } from "@/lib/adaptive/types";
import { formatMinutes } from "@/lib/courses/tracker";
import { formatDate } from "@/lib/tickets/format";
import { PlacementTest } from "@/components/paths/placement-test";

interface PlacementPanelProps {
  pathId: string;
  status: PlacementStatus;
}

export function PlacementPanel({ pathId, status }: PlacementPanelProps) {
  const [openedAt] = useState(() => Date.now());
  const [questions, setQuestions] = useState<PlacementQuestion[] | null>(null);
  const [pending, startTransition] = useTransition();

  if (!status.available && !status.level) return null;
  if (questions) return <PlacementTest pathId={pathId} questions={questions} onClose={() => setQuestions(null)} />;

  function start() {
    startTransition(async () => {
      const result = await startPlacementAction(pathId);
      if (!result.data) {
        toast.error(result.error ?? "Couldn't start the test.");
        return;
      }
      setQuestions(result.data.questions);
    });
  }

  function skip(tags: string[]) {
    startTransition(async () => {
      const result = await skipTopicsAction(pathId, tags);
      if (result.error) toast.error(result.error);
      else toast.success(`${tags.length} ${tags.length === 1 ? "topic" : "topics"} marked as known.`);
    });
  }

  function toggleAdaptive() {
    startTransition(async () => {
      const result = await setAdaptiveAction(pathId, !status.adaptive);
      if (result.error) toast.error(result.error);
    });
  }

  const canRetake = status.available && (!status.retake_at || Date.parse(status.retake_at) <= openedAt);

  return (
    <section aria-labelledby="placement-heading" className="card-base flex flex-col gap-3 p-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="section-title" id="placement-heading">
            {status.level ? <>Your level: <span className="capitalize">{status.level}</span> ({Math.round(status.percentage ?? 0)}%)</> : "Find your starting point"}
          </h2>
          <p className="text-sm text-muted-foreground">
            {status.level
              ? `About ${formatMinutes(status.estimated_minutes)} left at this level.${!canRetake && status.retake_at ? ` You can retake the test on ${formatDate(status.retake_at)}.` : ""}`
              : "Take a short test to see which topics you can skip and which need more practice."}
          </p>
        </div>
        {canRetake && <Button disabled={pending} size="sm" onClick={start}>{status.level ? "Retake test" : "Take the test"}</Button>}
      </div>
      {status.skippable.length > 0 && (
        <details>
          <summary className="cursor-pointer text-sm font-medium">You can skip {status.skippable.length} {status.skippable.length === 1 ? "topic" : "topics"}</summary>
          <ul className="my-2 max-h-48 list-disc overflow-y-auto ps-5 text-sm text-muted-foreground">
            {status.skippable.map((s) => <li key={s.topic_tag}>{s.title}</li>)}
          </ul>
          <Button disabled={pending} size="sm" variant="outline" onClick={() => skip(status.skippable.map((s) => s.topic_tag))}>
            Mark all as known
          </Button>
        </details>
      )}
      {status.level && (
        <Button className="self-start text-sm text-muted-foreground underline underline-offset-2" disabled={pending} variant="unstyled" onClick={toggleAdaptive}>
          {status.adaptive ? "Stop adding review topics to this path" : "Add review topics to this path when I need them"}
        </Button>
      )}
    </section>
  );
}
