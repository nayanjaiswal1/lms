"use client";

import { useState } from "react";
import { CalendarCheck, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { DatePickButton } from "@/components/paths/date-pick-button";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { RevisionStepList } from "@/components/paths/revision-step-list";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import type { PathItem } from "@/lib/server/paths";
import type { ProgressOp } from "@/lib/paths/progress-ops";
import { formatRevisionDate, fromDateInput, revisionState, toDateInput, type RevisionStep } from "@/lib/paths/revision";

interface RevisionPanelProps {
  item: PathItem;
}

const dayOf = (iso: string) => toDateInput(new Date(iso));

// Outside the component so the render stays pure (react-hooks/purity).
function todayInput(): string {
  return toDateInput(new Date());
}

/** The revision checkboxes of one problem and every action on them: check a step, pick dates, reset, no revision needed. */
export function RevisionPanel({ item }: RevisionPanelProps) {
  const { intervals } = useRevisionSchedule();
  const queue = useProgressQueue();
  const [confirmReset, setConfirmReset] = useState(false);
  const state = revisionState(item, intervals);
  const today = todayInput();
  const skipped = state.phase === "skipped";
  const complete = state.phase === "complete";
  const reviews = item.reviews ?? [];

  // Every change is queued and shown at once; the queue saves them together a moment later (and says if it can't).
  function apply(op: ProgressOp, message?: string, undoable = false) {
    queue.enqueue(item.topic_tag, op);
    setConfirmReset(false);
    if (!message) return;
    // A mistaken "revised" check is one tap away from being undone.
    toast.success(
      message,
      undoable ? { action: { label: "Undo", onClick: () => queue.enqueue(item.topic_tag, { type: "review_undo" }) } } : undefined,
    );
  }

  function toggle(step: RevisionStep) {
    if (step.state === "next") apply({ type: "review_add" }, "Revision saved.", true);
    else apply({ type: "review_undo" }, "Last revision removed.");
  }

  // A done revision stays between its neighbours (the solve before it, the next revision or today after it);
  // the next due date can move anywhere.
  function rangeFor(step: RevisionStep): { min?: string; max?: string } {
    if (step.state !== "done") return {};
    const before = step.no > 1 ? reviews[step.no - 2] : item.solved_at;
    const after = reviews[step.no];
    return { min: before ? dayOf(before) : undefined, max: after ? dayOf(after) : today };
  }

  function pickDate(step: RevisionStep, date: string) {
    const iso = fromDateInput(date);
    if (step.state === "done") apply({ type: "review_date", review_no: step.no, reviewed_at: iso }, "Date updated.");
    else apply({ type: "revision_at", revision_at: iso }, "Next revision moved.");
  }

  const lastMilestone = reviews.at(-1) ?? item.solved_at;

  return (
    <div className="space-y-4">
      <div>
        <p className="truncate text-sm font-medium text-foreground">{item.title}</p>
        <p className="text-xs text-muted-foreground">
          {skipped
            ? "No revision needed"
            : complete
              ? `All ${state.total} revisions done`
              : `${state.done} of ${state.total} revisions done`}
          {item.solved_at ? ` · solved ${formatRevisionDate(new Date(item.solved_at))}` : ""}
        </p>
      </div>

      <label
        className="flex cursor-pointer items-center gap-3 text-sm"
        htmlFor={`no-revision-${item.topic_tag}`}
      >
        <Checkbox
          checked={skipped}
          id={`no-revision-${item.topic_tag}`}
          onCheckedChange={(checked) => apply({ type: "no_revision", no_revision: checked === true })}
        />
        <span className="flex-1">No revision needed</span>
      </label>

      <RevisionStepList disabled={skipped} rangeFor={rangeFor} state={state} onPickDate={pickDate} onToggle={toggle} />

      <div className="flex items-center justify-between gap-2 border-t border-border pt-3">
        <DatePickButton
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-foreground"
          disabled={skipped || complete}
          label="Mark a revision done on another day"
          max={today}
          min={lastMilestone ? dayOf(lastMilestone) : undefined}
          value={today}
          onPick={(date) => apply({ type: "review_add", reviewed_at: fromDateInput(date) }, "Revision saved.", true)}
        >
          <CalendarCheck aria-hidden className="h-3.5 w-3.5" />
          Revised on another day
        </DatePickButton>
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-destructive"
          disabled={reviews.length === 0}
          type="button"
          variant="ghost"
          onClick={() => {
            if (!confirmReset) return setConfirmReset(true);
            apply({ type: "review_reset" }, "Revisions reset.");
          }}
        >
          <RotateCcw aria-hidden className="h-3.5 w-3.5" />
          {confirmReset ? "Click again to reset" : "Reset"}
        </Button>
      </div>
    </div>
  );
}
