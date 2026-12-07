import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { cn } from "@/lib/utils";
import { STATUS_LABEL, type Importance, type Question, type Status } from "@/lib/interview-bank/types";

const STATUS_CLASS: Record<Status, string> = {
  not_attempted: "border border-border text-muted-foreground",
  in_progress: "bg-primary/10 text-primary",
  needs_revision: "bg-warning/10 text-warning",
  mastered: "bg-success/10 text-success",
};

const IMPORTANCE_CLASS: Record<Importance, string> = {
  critical: "bg-destructive/10 text-destructive",
  high: "bg-warning/10 text-warning",
  medium: "bg-primary/10 text-primary",
  low: "border border-border text-muted-foreground",
};

export function StatusBadge({ status }: { status: Status }) {
  return <Badge className={cn("whitespace-nowrap", STATUS_CLASS[status])} variant="outline">{STATUS_LABEL[status]}</Badge>;
}

export function ImportanceBadge({ importance }: { importance: Importance }) {
  return <Badge className={cn("capitalize", IMPORTANCE_CLASS[importance])} variant="outline">{importance}</Badge>;
}

export function MasteryBar({ value, label }: { value: number; label: string }) {
  const fill = value >= 80 ? "progress-fill progress-fill-success" : "progress-fill";
  return (
    /* eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- styled track+fill (.progress-track) driven by a CSS var; a native <progress> can't express that fill */
    <div aria-label={label} aria-valuemax={100} aria-valuemin={0} aria-valuenow={value} className="progress-track" role="progressbar">
      <div className={fill} style={{ "--progress": `${value}%` } as React.CSSProperties} />
    </div>
  );
}

export function askClaudePrompt(q: Pick<Question, "id" | "title">): string {
  return `Using MindForge, quiz me on my question bank question ${q.id} ("${q.title}"). Read my past attempts first, ask follow-ups, then record my attempt.`;
}

export function TopicRow({ topic, mastery, sub }: { topic: string; mastery: number; sub?: string }) {
  return (
    <li className="grid grid-cols-[minmax(0,8rem)_1fr_3rem] items-center gap-3 text-sm">
      <span className="truncate" title={topic}>{topic}{sub ? <span className="block text-xs text-muted-foreground">{sub}</span> : null}</span>
      <MasteryBar label={`${topic} mastery`} value={mastery} />
      <span className="text-right tabular-nums text-muted-foreground">{mastery}%</span>
    </li>
  );
}
