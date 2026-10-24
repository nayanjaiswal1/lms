"use client";

import { useState, useTransition } from "react";
import { Ban, CalendarCheck, RotateCcw, Undo2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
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

/** The revision timeline of one problem and every action on it: mark revised, pick dates, undo, reset. */
export function RevisionPanel({ item }: RevisionPanelProps) {
  const { sheetId, intervals } = useRevisionSchedule();
  const [ui, setUi] = useState<PanelUi>(IDLE);
  const [pending, startTransition] = useTransition();
  const state = revisionState(item, intervals);
  const today = toDateInput(new Date());
  const complete = state.phase === "complete";

  function run(action: () => Promise<ActionResult<SheetItem>>, message?: string, undoable = false) {
    startTransition(async () => {
      const result = await action();
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't update the revision.");
        return;
      }
      setUi(IDLE);
      if (!message) return;
      // A mistaken "revised" click is one tap away from being undone.
      toast.success(
        message,
        undoable ? { action: { label: "Undo", onClick: () => void undoLastReviewAction(item.topic_tag, sheetId) } } : undefined,
      );
    });
  }

  function openEdit(step: RevisionStep) {
    if (step.state === "done") setUi({ mode: { kind: "edit", no: step.no }, date: toDateInput(step.date), confirmReset: false });
    else setUi({ mode: { kind: "reschedule" }, date: toDateInput(step.date), confirmReset: false });
  }

  // The earliest and latest day the open date field may take.
  const lastReview = item.reviews.at(-1);
  const bounds = (() => {
    const { mode } = ui;
    if (mode.kind === "new") return { min: toDateInput(new Date(lastReview ?? item.solved_at ?? today)), max: today };
    if (mode.kind === "edit") {
      const before = mode.no > 1 ? item.reviews[mode.no - 2] : item.solved_at;
      const after = item.reviews[mode.no];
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
    ui.mode.kind === "new"
      ? "Revised on"
      : ui.mode.kind === "edit"
        ? `Date of revision ${ui.mode.no}`
        : "Next revision on";

  return (
    <div className="space-y-3">
      <div>
        <p className="truncate text-sm font-medium text-foreground">{item.title}</p>
        <p className="text-xs text-muted-foreground">
          {complete
            ? `All ${state.total} revisions done`
            : `${state.done} of ${state.total} revisions done`}
          {item.solved_at ? ` · solved ${formatRevisionDate(new Date(item.solved_at))}` : ""}
        </p>
      </div>

      {state.phase === "skipped" ? (
        <div className="space-y-2 rounded-md border border-border bg-muted/30 p-3">
          <p className="text-sm text-foreground">Marked as no revision needed.</p>
          <p className="text-xs text-muted-foreground">It stays out of your due list. Your {item.reviews?.length ?? 0} past revisions are kept.</p>
          <Button
            disabled={pending}
            size="sm"
            type="button"
            variant="outline"
            onClick={() => run(() => setNoRevisionAction(item.topic_tag, sheetId, false), "Revisions resumed.")}
          >
            Resume revisions
          </Button>
        </div>
      ) : (
        <RevisionStepList disabled={pending} state={state} onEdit={openEdit} />
      )}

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

      {!complete && state.phase !== "skipped" && ui.mode.kind === "none" && (
        <div className="flex gap-2">
          <Button
            className="flex-1"
            disabled={pending}
            size="sm"
            type="button"
            onClick={() => run(() => recordReviewAction(item.topic_tag, sheetId), "Revision saved.", true)}
          >
            <CalendarCheck aria-hidden className="h-4 w-4" />
            Revised today
          </Button>
          <Button
            disabled={pending}
            size="sm"
            type="button"
            variant="outline"
            onClick={() => setUi({ mode: { kind: "new" }, date: today, confirmReset: false })}
          >
            Pick a date
          </Button>
        </div>
      )}

      <div className="flex items-center justify-between gap-2 border-t border-border pt-2">
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-foreground"
          disabled={pending || item.reviews.length === 0}
          type="button"
          variant="ghost"
          onClick={() => run(() => undoLastReviewAction(item.topic_tag, sheetId), "Last revision removed.")}
        >
          <Undo2 aria-hidden className="h-3.5 w-3.5" />
          Undo last
        </Button>
        <Button
          className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-destructive"
          disabled={pending || item.reviews.length === 0}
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
        {state.phase !== "skipped" && (
          <Button
            className="h-auto gap-1 p-0 text-xs font-normal text-muted-foreground hover:bg-transparent hover:text-foreground"
            disabled={pending}
            type="button"
            variant="ghost"
            onClick={() => run(() => setNoRevisionAction(item.topic_tag, sheetId, true), "No revision needed.")}
          >
            <Ban aria-hidden className="h-3.5 w-3.5" />
            No revision needed
          </Button>
        )}
      </div>
    </div>
  );
}
