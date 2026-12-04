import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { cn } from "@/lib/utils";
import { formatDateTime } from "@/lib/tickets/format";
import type { PracticeHistory } from "@/lib/courses/use-practice-history";
import { PRACTICE_LANGUAGE_LABEL, PRACTICE_VERDICT_LABEL, type PracticeSubmission } from "@/lib/courses/practice-types";

interface PracticeSubmissionsProps {
  history: PracticeHistory;
  problemId: string;
  onUseCode: (submission: PracticeSubmission) => void;
}

export function PracticeSubmissions({ history, problemId, onUseCode }: PracticeSubmissionsProps) {
  const current = history.problemId === problemId ? history : null;
  if (current?.error) return <p className="text-sm text-destructive" role="alert">{current.error}</p>;
  if (!current?.items) return <Skeleton className="h-24 w-full" />;
  if (current.items.length === 0) {
    return <p className="text-sm text-muted-foreground">No submissions yet. Press Submit to judge your code.</p>;
  }
  return (
    <ul className="flex flex-col divide-y divide-border">
      {current.items.map((s) => (
        <li className="flex items-center justify-between gap-3 py-3" key={s.id}>
          <div className="min-w-0">
            <p className={cn("text-sm font-semibold", s.status === "accepted" ? "text-success" : "text-destructive")}>
              {PRACTICE_VERDICT_LABEL[s.status]}
            </p>
            <p className="text-sm tabular-nums text-muted-foreground">
              {s.tests_passed}/{s.tests_total} passed, {PRACTICE_LANGUAGE_LABEL[s.language] ?? s.language}, {formatDateTime(s.created_at)}
            </p>
          </div>
          <Button size="sm" type="button" variant="outline" onClick={() => onUseCode(s)}>
            Load code
          </Button>
        </li>
      ))}
    </ul>
  );
}
