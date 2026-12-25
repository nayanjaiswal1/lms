"use client";

import { useState, useTransition } from "react";
import { Lightbulb } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PromptRenderer } from "@/components/shared/prompt-renderer";
import { revealPracticeHintAction } from "@/lib/courses/practice-actions";
import type { PracticeHints } from "@/lib/courses/practice-types";

const MAX_PENALTY_PCT = 50;

interface PracticeHintListProps {
  problemId: string;
  initial: PracticeHints;
  solved: boolean;
}

export function PracticeHintList({ problemId, initial, solved }: PracticeHintListProps) {
  const [hints, setHints] = useState(initial);
  const [pending, startTransition] = useTransition();
  const shown = hints.revealed.length;
  const costs = !solved && hints.penalty_pct > 0 && shown * hints.penalty_pct < MAX_PENALTY_PCT;

  const reveal = () =>
    startTransition(async () => {
      const res = await revealPracticeHintAction(problemId, shown).catch(() => null);
      if (res?.ok && res.data) setHints(res.data);
      else toast.error(res?.error ?? "Couldn't load the hint. Try again.");
    });

  return (
    <section aria-label="Hints" className="flex flex-col gap-3">
      <h2 className="text-base font-semibold">Hints ({shown} of {hints.count})</h2>
      <ol aria-live="polite" className="flex flex-col gap-3">
        {hints.revealed.map((text, i) => (
          <li className="border-l-2 border-border pl-4" key={i}>
            <PromptRenderer text={text} textClassName="text-sm leading-relaxed" />
          </li>
        ))}
      </ol>
      {shown < hints.count && (
        <Button className="touch-target self-start" disabled={pending} size="sm" type="button" variant="outline" onClick={reveal}>
          <Lightbulb aria-hidden className="h-4 w-4" />
          {shown === 0 ? "Show a hint" : "Show the next hint"}
          {costs && ` (−${hints.penalty_pct}% XP)`}
        </Button>
      )}
    </section>
  );
}
