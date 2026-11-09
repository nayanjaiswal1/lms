import { Check, TriangleAlert, Undo2 } from "lucide-react";
import { DatePickButton } from "@/components/paths/date-pick-button";
import { cn } from "@/lib/utils";
import { formatRevisionDate, toDateInput, type RevisionState, type RevisionStep } from "@/lib/paths/revision";

interface RevisionStepListProps {
  state: RevisionState;
  disabled: boolean;
  /** The days a revision's date may take: a done one between its neighbours, the next due date anywhere. */
  rangeFor: (step: RevisionStep) => { min?: string; max?: string };
  /** The next milestone was clicked: that revision was done today. */
  onMarkDone: () => void;
  /** The latest done milestone was clicked: take that revision back. */
  onUndo: () => void;
  /** A date was picked for a done step (its revision date) or the next step (its due date), as `YYYY-MM-DD`. */
  onPickDate: (step: RevisionStep, date: string) => void;
}

const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;

const MILESTONE = {
  done: "border-primary bg-primary text-primary-foreground",
  overdue: "border-destructive bg-destructive/10 text-destructive",
  due: "border-primary border-dashed bg-background text-foreground",
  next: "border-foreground bg-background text-foreground",
  upcoming: "border-border bg-background text-muted-foreground",
} as const;

type Tone = keyof typeof MILESTONE;

function toneOf(step: RevisionStep, state: RevisionState): Tone {
  if (step.state === "done") return "done";
  if (step.state === "upcoming") return "upcoming";
  return state.phase === "overdue" ? "overdue" : state.phase === "due" ? "due" : "next";
}

/** The one alert of the panel: the next revision is due today or late. */
function alertFor(state: RevisionState): { text: string; tone: "due" | "overdue" } | null {
  const next = state.steps.find((s) => s.state === "next");
  if (!next) return null;
  if (state.phase === "overdue") return { text: `Revision ${next.no} is ${plural(-(state.daysUntil ?? 0), "day")} overdue`, tone: "overdue" };
  if (state.phase === "due") return { text: `Revision ${next.no} is due today`, tone: "due" };
  return null;
}

/** The scheduled revisions of a problem as one timeline of numbered milestones; dates are what you read and edit. */
export function RevisionStepList({ state, disabled, rangeFor, onMarkDone, onUndo, onPickDate }: RevisionStepListProps) {
  const alert = disabled ? null : alertFor(state);

  return (
    <div className="flex flex-col gap-3">
      {alert && (
        <p
          className={cn(
            "flex items-center gap-2 rounded-md border px-3 py-2 text-xs font-medium",
            alert.tone === "overdue" ? "border-destructive/30 bg-destructive/10 text-destructive" : "border-primary/30 bg-primary/10 text-primary",
          )}
          role="alert"
        >
          <TriangleAlert aria-hidden className="h-3.5 w-3.5 shrink-0" />
          {alert.text}
        </p>
      )}

      <ol className={cn("flex items-start", disabled && "opacity-50")}>
        {state.steps.map((step, i) => {
          const tone = toneOf(step, state);
          // the next milestone marks itself done; the latest done one takes itself back; the rest are plain
          const act = !disabled && (step.state === "next" || (step.state === "done" && step.no === state.done));
          const circle = cn("relative z-raised flex h-7 w-7 items-center justify-center rounded-full border text-xs font-semibold", MILESTONE[tone]);
          const dateClass = cn("text-xs tabular-nums", tone === "overdue" ? "font-medium text-destructive" : step.state === "upcoming" ? "text-muted-foreground" : "text-foreground");
          return (
            <li className="relative flex min-w-0 flex-1 flex-col items-center gap-1.5" key={step.no}>
              {i > 0 && <span aria-hidden className={cn("absolute -left-1/2 right-1/2 top-3.5 h-0.5 -translate-y-1/2", step.state === "upcoming" || step.state === "next" ? "bg-border" : "bg-primary")} />}
              {act ? (
                <button
                  aria-label={step.state === "next" ? `Mark revision ${step.no} as done` : `Undo revision ${step.no}`}
                  className={cn(
                    circle,
                    "group cursor-pointer transition-colors focus-visible:ring-offset-0",
                    // hover previews the result: the next box fills softly with a check; a done box hollows out with an undo arrow
                    step.state === "next" ? "hover:bg-primary/15" : "hover:border-destructive hover:bg-background hover:text-destructive",
                  )}
                  title={step.state === "next" ? "Mark as done" : "Undo"}
                  type="button"
                  onClick={step.state === "next" ? onMarkDone : onUndo}
                >
                  <span className="group-hover:hidden">{step.no}</span>
                  {step.state === "next" ? (
                    <Check aria-hidden className="hidden h-3.5 w-3.5 group-hover:block" />
                  ) : (
                    <Undo2 aria-hidden className="hidden h-3.5 w-3.5 group-hover:block" />
                  )}
                </button>
              ) : (
                <span className={circle}>
                  <span className="sr-only">Revision </span>
                  {step.no}
                </span>
              )}
              {step.state === "upcoming" || disabled ? (
                <span className={dateClass}>
                  {step.state === "upcoming" ? "~" : ""}
                  {formatRevisionDate(step.date)}
                </span>
              ) : (
                <DatePickButton
                  className={cn("inline-flex h-auto p-0 font-normal underline decoration-dotted underline-offset-2 hover:bg-transparent", dateClass)}
                  label={step.state === "done" ? `Change the date of revision ${step.no}` : "Change the due date"}
                  value={toDateInput(step.date)}
                  {...rangeFor(step)}
                  onPick={(date) => onPickDate(step, date)}
                >
                  {formatRevisionDate(step.date)}
                </DatePickButton>
              )}
            </li>
          );
        })}
      </ol>

    </div>
  );
}
