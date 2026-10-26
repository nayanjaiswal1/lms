import { Star } from "lucide-react";
import type { FeedbackAuthorRole, SessionFeedback } from "@/lib/server/sessions";
import type { Terminology } from "@/lib/terminology";

interface SessionFeedbackListProps {
  feedback: SessionFeedback[];
  /** The org's words for its roles (resolveTerminology). */
  terms: Terminology;
}

export function SessionFeedbackList({ feedback, terms }: SessionFeedbackListProps) {
  if (feedback.length === 0) return null;
  const roleLabel: Record<FeedbackAuthorRole, string> = { student: terms.student, mentor: terms.teacher };

  return (
    <section className="flex flex-col gap-4">
      <h2 className="section-title">Feedback</h2>
      <div className="flex flex-col gap-3">
        {feedback.map((entry) => (
          <div className="rounded-lg border border-border bg-card p-4" key={entry.id}>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex min-w-0 items-center gap-2">
                <span className="truncate font-medium text-foreground">
                  {entry.author_name ?? roleLabel[entry.author_role]}
                </span>
                <span className="text-xs text-muted-foreground">{roleLabel[entry.author_role]}</span>
              </div>
              <span aria-hidden className="flex items-center gap-0.5 text-primary">
                {[1, 2, 3, 4, 5].map((n) => (
                  <Star className="h-3.5 w-3.5" fill={n <= entry.rating ? "currentColor" : "none"} key={n} />
                ))}
              </span>
            </div>
            {entry.comment && <p className="mt-2 text-sm text-muted-foreground">{entry.comment}</p>}
          </div>
        ))}
      </div>
    </section>
  );
}
