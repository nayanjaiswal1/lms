import type { CSSProperties } from "react";
import Link from "next/link";

import type { AssessmentResult } from "@/lib/assessments/types";
import { cn } from "@nayanjaiswal1/kit/lib/utils";
import ROUTES from "@/lib/routes";

interface AttemptTrailProps {
  result: AssessmentResult;
}

export function AttemptTrail({ result }: AttemptTrailProps) {
  const firstShown = result.attempt_count - result.attempts.length + 1;
  return (
    <ol aria-label={`Attempts at ${result.title}, oldest first`} className="flex shrink-0">
      {result.attempts.map((attempt, i) => {
        const score = Math.round(attempt.percentage);
        const number = firstShown + i;
        return (
          <li key={attempt.id}>
            <Link
              aria-label={`Attempt ${number}: ${score}%, ${attempt.passed ? "passed" : "not passed"}`}
              className="group/attempt flex w-11 flex-col items-center gap-1 rounded-md py-1 no-underline transition-colors duration-fast hover:bg-accent hover:no-underline"
              href={ROUTES.assessmentResult(attempt.id)}
              title={`Attempt ${number}`}
            >
              <span
                aria-hidden
                className="relative flex h-8 w-full items-end justify-center"
                style={{ "--score": `${Math.min(100, Math.max(6, attempt.percentage))}%`, "--pass": `${result.pass_percentage}%` } as CSSProperties}
              >
                <span className={cn("h-(--score) w-3 rounded-t-sm", attempt.passed ? "bg-success" : "bg-muted-foreground/40")} />
                <span className="absolute inset-x-0 bottom-(--pass) border-t border-dashed border-input" />
              </span>
              <span aria-hidden className={cn("text-xs tabular-nums", attempt.passed ? "font-medium text-foreground" : "text-muted-foreground")}>
                {score}%
              </span>
            </Link>
          </li>
        );
      })}
    </ol>
  );
}
