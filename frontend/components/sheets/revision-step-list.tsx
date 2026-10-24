import { Check, Circle, Pencil } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { formatRevisionDate, type RevisionState, type RevisionStep } from "@/lib/sheets/revision";

interface RevisionStepListProps {
  state: RevisionState;
  disabled: boolean;
  /** Edit the date of a revision already done (`no`), or move the next due date (`next`). */
  onEdit: (step: RevisionStep) => void;
}

const STEP_ICON_CLASS: Record<RevisionStep["state"], string> = {
  done: "border-success bg-success text-success-foreground",
  next: "border-primary text-primary",
  upcoming: "border-border text-muted-foreground/60",
};

function dueNote(state: RevisionState): string {
  if (state.phase === "overdue") return "overdue";
  return state.phase === "due" ? "today" : "";
}

/** The timeline of a problem's revisions: which are done and when, what is due next, what follows. */
export function RevisionStepList({ state, disabled, onEdit }: RevisionStepListProps) {
  return (
    <ol className="space-y-1">
      {state.steps.map((step) => {
        const editable = step.state !== "upcoming";
        return (
          <li className="flex items-center gap-3 rounded-md px-1 py-1.5" key={step.no}>
            <span
              aria-hidden
              className={cn("flex h-5 w-5 shrink-0 items-center justify-center rounded-full border", STEP_ICON_CLASS[step.state])}
            >
              {step.state === "done" ? <Check className="h-3 w-3" /> : <Circle className="h-1.5 w-1.5 fill-current" />}
            </span>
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
            {editable && (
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
