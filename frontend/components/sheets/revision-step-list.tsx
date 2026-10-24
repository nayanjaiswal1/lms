import { Pencil } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { cn } from "@/lib/utils";
import { formatRevisionDate, type RevisionState, type RevisionStep } from "@/lib/sheets/revision";

interface RevisionStepListProps {
  state: RevisionState;
  disabled: boolean;
  /** Check the next step (revised today) or uncheck the latest one done (undo it). */
  onToggle: (step: RevisionStep) => void;
  /** Edit the date of a revision already done, or move the next due date. */
  onEdit: (step: RevisionStep) => void;
}

function dueNote(state: RevisionState): string {
  if (state.phase === "overdue") return "overdue";
  return state.phase === "due" ? "today" : "";
}

/** The revisions of a problem as checkboxes: checked = done (with its date), the next one is due, the rest are planned. */
export function RevisionStepList({ state, disabled, onToggle, onEdit }: RevisionStepListProps) {
  return (
    <ol className="space-y-1">
      {state.steps.map((step) => {
        // Only the next step can be checked and only the latest one done unchecked, so the order always holds.
        const toggleable = step.state === "next" || (step.state === "done" && step.no === state.done);
        return (
          <li className="flex items-center gap-3 rounded-md px-1 py-1.5" key={step.no}>
            <Checkbox
              aria-label={`Revision ${step.no}`}
              checked={step.state === "done"}
              disabled={disabled || !toggleable}
              onCheckedChange={() => onToggle(step)}
            />
            <div className="min-w-0 flex-1">
              <p className={cn("text-sm", step.state === "upcoming" ? "text-muted-foreground" : "font-medium text-foreground")}>
                Revision {step.no}
              </p>
              <p className="text-xs text-muted-foreground">
                {step.state === "done" ? "Done" : step.state === "next" ? "Due" : "Planned"} · {step.days}d after{" "}
                {step.no === 1 ? "solving" : `revision ${step.no - 1}`}
              </p>
            </div>
            <span
              className={cn(
                "shrink-0 text-xs tabular-nums",
                step.state === "next" && state.phase === "overdue" && "font-medium text-destructive",
                step.state === "next" && state.phase === "due" && "font-medium text-warning",
                step.state === "upcoming" && "text-muted-foreground",
              )}
            >
              {step.state === "upcoming" ? "~" : ""}
              {formatRevisionDate(step.date)}
              {step.state === "next" && dueNote(state) ? ` · ${dueNote(state)}` : ""}
            </span>
            {step.state !== "upcoming" && (
              <Button
                aria-label={step.state === "done" ? `Change the date of revision ${step.no}` : "Change the due date"}
                className="h-7 w-7 shrink-0 text-muted-foreground"
                disabled={disabled}
                size="icon"
                type="button"
                variant="ghost"
                onClick={() => onEdit(step)}
              >
                <Pencil aria-hidden className="h-3.5 w-3.5" />
              </Button>
            )}
          </li>
        );
      })}
    </ol>
  );
}
