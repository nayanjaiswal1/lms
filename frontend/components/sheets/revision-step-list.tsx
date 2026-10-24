import { Pencil } from "lucide-react";
import { Badge } from "@/components/ui/badge";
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

const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;

const BADGE_CLASS = {
  done: "border-success/30 bg-success/10 text-success",
  due: "border-warning/30 bg-warning/10 text-warning",
  overdue: "border-destructive/30 bg-destructive/10 text-destructive",
  upcoming: "border-border bg-muted text-muted-foreground",
} as const;

/** What the badge on a step says, and how urgent it looks; null for a step that is only planned. */
function badgeFor(step: RevisionStep, state: RevisionState): { text: string; tone: keyof typeof BADGE_CLASS } | null {
  if (step.state === "done") return { text: "Done", tone: "done" };
  if (step.state === "upcoming") return null;
  const days = state.daysUntil ?? 0;
  if (state.phase === "overdue") return { text: `${plural(-days, "day")} overdue`, tone: "overdue" };
  if (state.phase === "due") return { text: "Due today", tone: "due" };
  return { text: `Due in ${plural(days, "day")}`, tone: "upcoming" };
}

/** The revisions of a problem as checkboxes: checked = done, the next one is due, the rest are planned. */
export function RevisionStepList({ state, disabled, rangeFor, onToggle, onPickDate }: RevisionStepListProps) {
  return (
    <ol className="space-y-1">
      {state.steps.map((step) => {
        // Only the next step can be checked and only the latest one done unchecked, so the order always holds.
        const toggleable = step.state === "next" || (step.state === "done" && step.no === state.done);
        const badge = badgeFor(step, state);
        const rule = `${plural(step.days, "day")} after ${step.no === 1 ? "solving" : `revision ${step.no - 1}`}`;
        return (
          <li className="flex items-center gap-3 rounded-md px-2 py-2 hover:bg-muted/40" key={step.no}>
            <Checkbox
              aria-label={`Revision ${step.no}`}
              checked={step.state === "done"}
              disabled={disabled || !toggleable}
              onCheckedChange={() => onToggle(step)}
            />
            <div className="min-w-0 flex-1 space-y-0.5">
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <p className={cn("text-sm", step.state === "upcoming" ? "text-muted-foreground" : "font-medium text-foreground")}>
                  Revision {step.no}
                </p>
                {badge && (
                  <Badge className={cn("px-2 py-0 text-xs font-medium", BADGE_CLASS[badge.tone])} variant="outline">
                    {badge.text}
                  </Badge>
                )}
              </div>
              <p className="text-xs text-muted-foreground">
                <span className={cn("tabular-nums", step.state !== "upcoming" && "text-foreground/80")}>
                  {step.state === "upcoming" ? "~" : ""}
                  {formatRevisionDate(step.date)}
                </span>
                <span aria-hidden className="mx-1.5">
                  ·
                </span>
                {rule}
              </p>
            </div>
            {step.state !== "upcoming" && (
              <DatePickButton
                className="h-8 w-8 shrink-0 p-0 text-muted-foreground"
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
