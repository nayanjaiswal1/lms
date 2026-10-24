"use client";

import { useState, useTransition } from "react";
import { CalendarCheck, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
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

// What the date field below the timeline is currently for. One state object keeps the panel inside the
// two-useState budget.
type DateMode =
  | { kind: "none" }
  | { kind: "new" }
  | { kind: "edit"; no: number }
  | { kind: "reschedule" };

interface PanelUi {
  mode: DateMode;
  date: string;
  confirmReset: boolean;
}

const IDLE: PanelUi = { mode: { kind: "none" }, date: "", confirmReset: false };

/** The revision checkboxes of one problem and every action on them: check a step, pick dates, reset, no revision needed. */
export function RevisionPanel({ item }: RevisionPanelProps) {
  const { sheetId, intervals } = useRevisionSchedule();
  const [ui, setUi] = useState<PanelUi>(IDLE);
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
      setUi(IDLE);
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

  function openEdit(step: RevisionStep) {
    if (step.state === "done") setUi({ mode: { kind: "edit", no: step.no }, date: toDateInput(step.date), confirmReset: false });
    else setUi({ mode: { kind: "reschedule" }, date: toDateInput(step.date), confirmReset: false });
  }

  // The earliest and latest day the open date field may take.
  const bounds = (() => {
    const { mode } = ui;
    if (mode.kind === "new") return { min: toDateInput(new Date(reviews.at(-1) ?? item.solved_at ?? today)), max: today };
    if (mode.kind === "edit") {
      const before = mode.no > 1 ? reviews[mode.no - 2] : item.solved_at;
      const after = reviews[mode.no];
      return { min: before ? toDateInput(new Date(before)) : undefined, max: after ? toDateInput(new Date(after)) : today };
    }
    return { min: undefined, max: undefined };
  })();

  function submitDate(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!ui.date) return;
    const iso = fromDateInput(ui.date);
    const { mode } = ui;
    if (mode.kind === "new") run(() => recordReviewAction(item.topic_tag, sheetId, iso), "Revision saved.", true);
    else if (mode.kind === "edit") run(() => updateReviewDateAction(item.topic_tag, sheetId, mode.no, iso), "Date updated.");
    else if (mode.kind === "reschedule") run(() => updateProgressRevisionAction(item.topic_tag, iso), "Next revision moved.");
  }

  const heading =
    ui.mode.kind === "new" ? "Revised on" : ui.mode.kind === "edit" ? `Date of revision ${ui.mode.no}` : "Next revision on";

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
          id={`no-revision-${item.topic_tag}`}
          disabled={pending}
          onCheckedChange={(checked) => run(() => setNoRevisionAction(item.topic_tag, sheetId, checked === true))}
        />
        <span className="flex-1">No revision needed</span>
      </label>

      <RevisionStepList disabled={pending || skipped} state={state} onEdit={openEdit} onToggle={toggle} />

      {ui.mode.kind !== "none" && (
        <form className="space-y-2 rounded-md border border-border bg-muted/30 p-3" onSubmit={submitDate}>
          <label className="text-xs font-medium text-muted-foreground" htmlFor={`revision-date-${item.topic_tag}`}>
            {heading}
          </label>
          <Input
            id={`revision-date-${item.topic_tag}`}
            max={bounds.max}
            min={bounds.min}
            required
            type="date"
            value={ui.date}
            onChange={(e) => setUi((u) => ({ ...u, date: e.target.value }))}
          />
          <div className="flex justify-end gap-2">
            <Button size="sm" type="button" variant="ghost" onClick={() => setUi(IDLE)}>
              Cancel
            </Button>
            <Button disabled={pending} size="sm" type="submit">
              Save
            </Button>
          </div>
        </form>
      )}

      <div className="flex items-center justify-between gap-2 border-t border-border pt-2">
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-foreground"
          disabled={pending || skipped || complete || ui.mode.kind !== "none"}
          type="button"
          variant="ghost"
          onClick={() => setUi({ mode: { kind: "new" }, date: today, confirmReset: false })}
        >
          <CalendarCheck aria-hidden className="h-3.5 w-3.5" />
          Revised on another day
        </Button>
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-destructive"
          disabled={pending || reviews.length === 0}
          type="button"
          variant="ghost"
          onClick={() => {
            if (!ui.confirmReset) return setUi((u) => ({ ...u, confirmReset: true }));
            run(() => resetReviewsAction(item.topic_tag, sheetId), "Revisions reset.");
          }}
        >
          <RotateCcw aria-hidden className="h-3.5 w-3.5" />
          {ui.confirmReset ? "Click again to reset" : "Reset"}
        </Button>
      </div>
    </div>
  );
}
