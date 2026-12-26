import { humanizeKey } from "@/lib/humanize";
import Link from "next/link";
import { CalendarClock, Loader2 } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { AssignedState } from "@/lib/assessments/student-view";
import type { AssignedAssessment } from "@/lib/assessments/types";
import { formatLastActive } from "@/lib/mentoring/format";
import ROUTES from "@/lib/routes";

const UNLIMITED_ATTEMPTS = 100;

const BLOCKED_LABEL: Partial<Record<AssignedState, string>> = {
  upcoming: "Not open yet",
  closed: "Closed",
  exhausted: "No attempts left",
};

interface AssignedCardProps {
  assessment: AssignedAssessment;
  state: AssignedState;
}

export function AssignedCard({ assessment: a, state }: AssignedCardProps) {
  return (
    <article className="card-base flex flex-col gap-4">
      <div className="flex items-start justify-between gap-2">
        <h3 className="subsection-title min-w-0 break-words">{a.title}</h3>
        <Badge className="shrink-0" variant="secondary">{a.type === "mcq" ? "MCQ" : humanizeKey(a.type)}</Badge>
      </div>
      {a.description && <p className="line-clamp-2 text-sm text-muted-foreground">{a.description}</p>}

      <p className="flex flex-wrap gap-x-4 gap-y-1 text-xs tabular-nums text-muted-foreground">
        <span>{a.duration_minutes} min</span>
        <span>{a.question_count === 1 ? "1 question" : `${a.question_count} questions`}</span>
        <span>Pass mark {Math.round(a.pass_percentage)}%</span>
        <span>
          {a.max_attempts >= UNLIMITED_ATTEMPTS ? `${a.attempts_used} attempts used, no limit` : `${a.attempts_used} of ${a.max_attempts} attempts used`}
        </span>
      </p>

      <AssignedWindow assessment={a} state={state} />

      {state === "evaluating" && (
        <p className="ai-surface flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium text-ai">
          <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" />
          AI is reviewing your answers…
        </p>
      )}

      {a.best_percentage !== null && state !== "evaluating" && (
        <p className="text-sm">
          Best score{" "}
          <span className={a.best_passed ? "font-semibold text-success" : "font-semibold text-destructive"}>
            {Math.round(a.best_percentage)}%, {a.best_passed ? "passed" : "not passed"}
          </span>
        </p>
      )}

      <div className="mt-auto">
        <AssignedAction assessment={a} state={state} />
      </div>
    </article>
  );
}

function AssignedWindow({ assessment: a, state }: AssignedCardProps) {
  const at = state === "upcoming" ? a.starts_at : a.ends_at;
  if (!at || state === "exhausted") return null;
  const verb = state === "upcoming" ? "Opens" : state === "closed" ? "Closed" : "Closes";
  return (
    <p className="flex items-center gap-1.5 text-sm text-foreground">
      <CalendarClock aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
      <time dateTime={at}>{verb} {formatLastActive(at)}</time>
    </p>
  );
}

function AssignedAction({ assessment: a, state }: AssignedCardProps) {
  const blocked = BLOCKED_LABEL[state];
  if (blocked) {
    return <Button disabled className="w-full" variant="outline">{blocked}</Button>;
  }
  if (state === "evaluating" && a.evaluating_attempt_id) {
    return (
      <Button asChild className="w-full" variant="outline">
        <Link href={ROUTES.assessmentResult(a.evaluating_attempt_id)}>View progress</Link>
      </Button>
    );
  }
  const label = state === "resume" ? "Resume test" : state === "retake" ? "Retake test" : "Start test";
  return (
    <Button asChild className="w-full" variant={state === "retake" && a.best_passed ? "outline" : "default"}>
      <Link href={ROUTES.assessmentTake(a.id)}>{label}</Link>
    </Button>
  );
}
