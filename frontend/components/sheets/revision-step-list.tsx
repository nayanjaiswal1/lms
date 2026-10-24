import { Pencil } from "lucide-react";
import { Checkbox } from "@/components/ui/checkbox";
import { DatePickButton } from "@/components/sheets/date-pick-button";
import { cn } from "@/lib/utils";
import { formatRevisionDate, toDateInput, type RevisionState, type RevisionStep } from "@/lib/sheets/revision";

interface RevisionStepListProps {
  state: RevisionState;
  disabled: boolean;
  /** The days a revision's date may take: a done one between its neighbours, the next due date anywhere. */
  rangeFor: (step: RevisionStep) => { min?: string; max?: string };
  /** Check the next step (revised today) or uncheck the latest one done (undo it). */
  onToggle: (step: RevisionStep) => void;
  /** A date was picked for a done step (its revision date) or the next step (its due date), as `YYYY-MM-DD`. */
  onPickDate: (step: RevisionStep, date: string) => void;
}

function dueNote(state: RevisionState): string {
  if (state.phase === "overdue") return " · overdue";
  return state.phase === "due" ? " · today" : "";
}

/** The revisions of a problem as checkboxes: checked = done, the next one is due, the rest are planned. */
export function RevisionStepList({ state, disabled, rangeFor, onToggle, onPickDate }: RevisionStepListProps) {
  return (
    <ol className="space-y-0.5">
      {state.steps.map((step) => {
        // Only the next step can be checked and only the latest one done unchecked, so the order always holds.
        const toggleable = step.state === "next" || (step.state === "done" && step.no === state.done);
        const when = formatRevisionDate(step.date);
        const after = `${step.days}d after ${step.no === 1 ? "solving" : `revision ${step.no - 1}`}`;
        return (
          <li className="flex items-center gap-3 px-1 py-1" key={step.no}>
            <Checkbox
              aria-label={`Revision ${step.no}`}
              checked={step.state === "done"}
              disabled={disabled || !toggleable}
              onCheckedChange={() => onToggle(step)}
            />
            <div className="min-w-0 flex-1">
              <p className={cn("text-sm leading-tight", step.state === "upcoming" ? "text-muted-foreground" : "font-medium text-foreground")}>
                Revision {step.no}
              </p>
              <p className="text-xs leading-tight text-muted-foreground">
                <span
                  className={cn(
                    "tabular-nums",
                    step.state === "next" && state.phase === "overdue" && "font-medium text-destructive",
                    step.state === "next" && state.phase === "due" && "font-medium text-warning",
                  )}
                >
                  {step.state === "done" ? "Done " : step.state === "next" ? "Due " : "~"}
                  {when}
                  {step.state === "next" ? dueNote(state) : ""}
                </span>{" "}
                · {after}
              </p>
            </div>
            {step.state !== "upcoming" && (
              <DatePickButton
                className="h-7 w-7 shrink-0 p-0 text-muted-foreground"
                disabled={disabled}
                label={step.state === "done" ? `Change the date of revision ${step.no}` : "Change the due date"}
                value={toDateInput(step.date)}
                {...rangeFor(step)}
                onPick={(date) => onPickDate(step, date)}
              >
                <Pencil aria-hidden className="h-3.5 w-3.5" />
              </DatePickButton>
            )}
          </li>
        );
      })}
    </ol>
  );
}
