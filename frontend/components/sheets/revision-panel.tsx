"use client";

import { useState, useTransition } from "react";
import { CalendarCheck, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { DatePickButton } from "@/components/sheets/date-pick-button";
import { RevisionStepList } from "@/components/sheets/revision-step-list";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import {
  recordReviewAction,
  resetReviewsAction,
  setNoRevisionAction,
  undoLastReviewAction,
  updateProgressRevisionAction,
  updateReviewDateAction,
} from "@/lib/sheets/actions";
import type { ActionResult } from "@/lib/server/api";
import type { SheetItem } from "@/lib/server/sheets";
import { formatRevisionDate, fromDateInput, revisionState, toDateInput, type RevisionStep } from "@/lib/sheets/revision";

interface RevisionPanelProps {
  item: SheetItem;
}

const dayOf = (iso: string) => toDateInput(new Date(iso));

/** The revision checkboxes of one problem and every action on them: check a step, pick dates, reset, no revision needed. */
export function RevisionPanel({ item }: RevisionPanelProps) {
  const { sheetId, intervals } = useRevisionSchedule();
  const [confirmReset, setConfirmReset] = useState(false);
  const [pending, startTransition] = useTransition();
  const state = revisionState(item, intervals);
  const today = toDateInput(new Date());
  const skipped = state.phase === "skipped";
  const complete = state.phase === "complete";
  const reviews = item.reviews ?? [];

  function run(action: () => Promise<ActionResult<SheetItem>>, message?: string, undoable = false) {
    startTransition(async () => {
      const result = await action();
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't update the revision.");
        return;
      }
      setConfirmReset(false);
      if (!message) return;
      // A mistaken "revised" check is one tap away from being undone.
      toast.success(
        message,
        undoable ? { action: { label: "Undo", onClick: () => void undoLastReviewAction(item.topic_tag, sheetId) } } : undefined,
      );
    });
  }

  function toggle(step: RevisionStep) {
    if (step.state === "next") run(() => recordReviewAction(item.topic_tag, sheetId), "Revision saved.", true);
    else run(() => undoLastReviewAction(item.topic_tag, sheetId), "Last revision removed.");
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
    if (step.state === "done") run(() => updateReviewDateAction(item.topic_tag, sheetId, step.no, iso), "Date updated.");
    else run(() => updateProgressRevisionAction(item.topic_tag, iso), "Next revision moved.");
  }

  const lastMilestone = reviews.at(-1) ?? item.solved_at;

  return (
    <div className="space-y-3">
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
        className="flex cursor-pointer items-center gap-3 rounded-md border border-border px-3 py-2 text-sm"
        htmlFor={`no-revision-${item.topic_tag}`}
      >
        <Checkbox
          checked={skipped}
          disabled={pending}
          id={`no-revision-${item.topic_tag}`}
          onCheckedChange={(checked) => run(() => setNoRevisionAction(item.topic_tag, sheetId, checked === true))}
        />
        <span className="flex-1">No revision needed</span>
      </label>

      <RevisionStepList
        disabled={pending || skipped}
        rangeFor={rangeFor}
        state={state}
        onPickDate={pickDate}
        onToggle={toggle}
      />

      <div className="flex items-center justify-between gap-2 border-t border-border pt-2">
        <DatePickButton
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-foreground"
          disabled={pending || skipped || complete}
          label="Mark a revision done on another day"
          max={today}
          min={lastMilestone ? dayOf(lastMilestone) : undefined}
          value={today}
          onPick={(date) => run(() => recordReviewAction(item.topic_tag, sheetId, fromDateInput(date)), "Revision saved.", true)}
        >
          <CalendarCheck aria-hidden className="h-3.5 w-3.5" />
          Revised on another day
        </DatePickButton>
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-destructive"
          disabled={pending || reviews.length === 0}
          type="button"
          variant="ghost"
          onClick={() => {
            if (!confirmReset) return setConfirmReset(true);
            run(() => resetReviewsAction(item.topic_tag, sheetId), "Revisions reset.");
          }}
        >
          <RotateCcw aria-hidden className="h-3.5 w-3.5" />
          {confirmReset ? "Click again to reset" : "Reset"}
        </Button>
      </div>
    </div>
  );
}
