import Link from "next/link";
import { ChevronRight, Star } from "lucide-react";
import { JournalMarkdown } from "@/components/journal/journal-markdown";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { STATUS_LABEL, isDue, type Importance, type PointStatus, type Question } from "@/lib/questions/types";

const STATUS_CLASS: Record<PointStatus, string> = {
  new: "border border-border text-muted-foreground",
  learning: "bg-primary/10 text-primary",
  taught: "bg-primary/10 text-primary",
  fixed: "bg-success/10 text-success",
  gap: "bg-warning/10 text-warning",
  stuck: "bg-destructive/10 text-destructive",
  mastered: "bg-success/10 text-success",
  known: "bg-success/10 text-success",
  suppressed: "border border-border text-muted-foreground",
};

const IMPORTANCE_CLASS: Record<Importance, string> = {
  critical: "bg-destructive/10 text-destructive",
  high: "bg-warning/10 text-warning",
  medium: "bg-primary/10 text-primary",
  low: "border border-border text-muted-foreground",
};

export function StatusBadge({ status }: { status: PointStatus }) {
  return <Badge className={cn("whitespace-nowrap", STATUS_CLASS[status])} variant="outline">{STATUS_LABEL[status]}</Badge>;
}

export function ImportanceBadge({ importance }: { importance: Importance }) {
  return <Badge className={cn("capitalize", IMPORTANCE_CLASS[importance])} variant="outline">{importance}</Badge>;
}

/** Answer text under a "Show answer" toggle, so the learner tries first. A leading "Answer" heading is dropped: the toggle already says it. */
export function HiddenAnswer({ answer, takeaways = [] }: { answer: string; takeaways?: string[] }) {
  const body = answer.replace(/^\s*(#{1,6}\s*|\*\*)answer:?(\*\*)?\s*\n+/i, "");
  return (
    <details className="group/ans rounded-md border">
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 px-3 text-sm font-medium text-primary hover:bg-muted/50 lg:min-h-9 [&::-webkit-details-marker]:hidden">
        <ChevronRight aria-hidden className="size-4 transition-transform group-open/ans:rotate-90 motion-reduce:transition-none" />
        <span className="group-open/ans:hidden">Show answer</span>
        <span className="hidden group-open/ans:inline">Hide answer</span>
      </summary>
      <div className="flex flex-col gap-3 border-t p-3 text-sm">
        <JournalMarkdown content={body} />
        {takeaways.length > 0 && <ul className="list-disc pl-5 text-muted-foreground marker:text-border">{takeaways.map((t) => <li key={t}>{t}</li>)}</ul>}
      </div>
    </details>
  );
}

export function DueBadge() {
  return <Badge className="whitespace-nowrap bg-warning/10 text-warning" variant="outline">Due</Badge>;
}

export function MasteryBar({ value, label }: { value: number; label: string }) {
  const fill = value >= 75 ? "progress-fill progress-fill-success" : "progress-fill";
  return (
    /* eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- styled track+fill (.progress-track) driven by a CSS var; a native <progress> can't express that fill */
    <div aria-label={label} aria-valuemax={100} aria-valuemin={0} aria-valuenow={value} className="progress-track" role="progressbar">
      <div className={fill} style={{ "--progress": `${value}%` } as React.CSSProperties} />
    </div>
  );
}

export function askClaudePrompt(q?: Pick<Question, "id" | "title">): string {
  return q
    ? `Using MindForge, quiz me on my saved question ${q.id} ("${q.title}"). Read my past attempts first, ask follow-ups, then record my attempt.`
    : "Using MindForge, check what I should revise next, quiz me on my weakest saved questions, and record each attempt.";
}

export function topicHref(concept: string) {
  return `${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(concept)}`;
}

export function questionHref(q: Pick<Question, "id" | "subject" | "concept">) {
  return q.id ? ROUTES.learningQuestion(q.id) : ROUTES.learningConcept(q.subject, q.concept);
}

export function TopicRow({ concept, mastery, sub }: { concept: string; mastery: number; sub?: string }) {
  return (
    <li>
      <Link className="grid grid-cols-[minmax(0,9rem)_1fr_3rem] items-center gap-3 rounded-md text-sm hover:text-primary" href={topicHref(concept)}>
        <span className="truncate" title={concept}>{concept}{sub ? <span className="block text-xs text-muted-foreground">{sub}</span> : null}</span>
        <MasteryBar label={`${concept} mastery`} value={mastery} />
        <span className="text-right tabular-nums text-muted-foreground">{mastery}%</span>
      </Link>
    </li>
  );
}

function QuestionMeta({ q }: { q: Question }) {
  return (
    <span className="text-xs text-muted-foreground">
      {q.concept} · {q.attempt_count ? `${q.attempt_count} ${q.attempt_count === 1 ? "attempt" : "attempts"}` : "Not attempted"}
    </span>
  );
}

export function QuestionLink({ q, children }: { q: Question; children?: React.ReactNode }) {
  return (
    <li>
      <Link className="flex items-start justify-between gap-3 px-1 py-2.5 hover:text-primary" href={questionHref(q)}>
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="flex items-start gap-1.5">
            {q.starred && <Star aria-label="Starred" className="mt-0.5 h-3.5 w-3.5 shrink-0 fill-warning text-warning" />}
            <span className="line-clamp-2 text-sm font-medium">{q.title}</span>
          </span>
          <QuestionMeta q={q} />
        </span>
        <span className="flex shrink-0 flex-col items-end gap-1">
          {children ?? (
            <>
              {isDue(q) ? <DueBadge /> : <StatusBadge status={q.status} />}
              <ImportanceBadge importance={q.importance} />
            </>
          )}
        </span>
      </Link>
    </li>
  );
}
