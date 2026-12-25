"use client";

import { useState, useTransition } from "react";
import { Lock } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PromptRenderer } from "@/components/shared/prompt-renderer";
import { getPracticeEditorialAction, giveUpPracticeAction } from "@/lib/courses/practice-actions";
import type { PracticeEditorialState } from "@/lib/courses/practice-types";

interface PracticeEditorialProps {
  problemId: string;
  state: PracticeEditorialState;
  solved: boolean;
  attempts: number;
}

export function PracticeEditorial({ problemId, state, solved, attempts }: PracticeEditorialProps) {
  const [view, setView] = useState<{ markdown?: string; error?: string }>({});
  const [pending, startTransition] = useTransition();
  const unlocked = state.unlocked || solved;
  const toGo = Math.max(state.attempts_to_go - attempts, 0);

  const open = () =>
    startTransition(async () => {
      const allowed = unlocked ? null : await giveUpPracticeAction(problemId).catch(() => ({ ok: false, error: undefined }));
      const res = allowed && !allowed.ok ? allowed : await getPracticeEditorialAction(problemId).catch(() => null);
      if (res?.ok && "data" in res && res.data && "markdown" in res.data) setView({ markdown: res.data.markdown });
      else setView({ error: res?.error ?? "Couldn't load the editorial. Try again." });
    });

  if (view.markdown) return <PromptRenderer text={view.markdown} textClassName="text-base leading-relaxed" />;
  return (
    <div className="empty-state">
      <Lock aria-hidden className="empty-state-icon" />
      <p className="text-sm">
        {solved && "You solved this problem. Compare your solution with ours."}
        {!solved && unlocked && "Reading the editorial before you solve the problem marks it as solved with help."}
        {!unlocked && toGo > 0 && `Solve the problem to unlock the editorial, or submit ${toGo} more ${toGo === 1 ? "attempt" : "attempts"} to be able to give up.`}
        {!unlocked && toGo === 0 && "Solve the problem to unlock the editorial, or give up to read it now. It will count as solved with help."}
      </p>
      {view.error && <p className="text-sm text-destructive" role="alert">{view.error}</p>}
      {(unlocked || toGo === 0) && (
        <Button disabled={pending} size="sm" type="button" variant="outline" onClick={open}>
          {unlocked ? "Read the editorial" : "Give up and read it"}
        </Button>
      )}
    </div>
  );
}
