"use client";

import { Check, CalendarCheck, ExternalLink, Folder, RotateCcw, Star, Circle } from "lucide-react";
import { DifficultyBadge } from "@/components/paths/difficulty-badge";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { checkState, type CheckState } from "@/lib/paths/check-state";
import { safeHref } from "@/lib/paths/plan";
import { formatRevisionDate, revisionState } from "@/lib/paths/revision";
import { useToday } from "@/lib/paths/use-today";
import type { PathItem } from "@/lib/server/paths";
import { cn } from "@/lib/utils";
import { TopicStatusSelect } from "@/components/paths/topic-status-select";
import { isOpen } from "@/lib/paths/status";

const STATE_ICON: Record<CheckState, typeof Check> = { todo: Circle, done: Check, due: RotateCcw };
const STATE_CLASS: Record<CheckState, string> = { todo: "text-muted-foreground", done: "text-primary", due: "text-primary" };
const STATE_LABEL: Record<CheckState, string> = { todo: "Not solved", done: "Solved", due: "Revision due" };

const CHIP = "inline-flex items-center gap-1.5 text-xs text-muted-foreground";

export function PathNoteQuestion({ item }: { item: PathItem }) {
  const { intervals } = useRevisionSchedule();
  const today = useToday();
  const state = checkState(item, intervals, today);
  const StateIcon = STATE_ICON[state];
  const href = safeHref(item.external_url);
  const revision = today && !isOpen(item.status) ? revisionState(item, intervals, today) : null;
  const showRevision = revision && revision.phase !== "unsolved";

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-start gap-2">
        <StateIcon aria-hidden className={cn("mt-0.5 h-4 w-4 shrink-0", STATE_CLASS[state])} />
        <span className="sr-only">{STATE_LABEL[state]}</span>
        <h3 className="min-w-0 flex-1 text-sm font-semibold leading-snug text-foreground">
          {href ? (
            <a className="inline-flex items-center gap-1.5 hover:text-primary" href={href} rel="noopener noreferrer" target="_blank">
              <span>{item.title}</span>
              <ExternalLink aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </a>
          ) : (
            item.title
          )}
        </h3>
        {item.is_starred && (
          <>
            <Star aria-hidden className="mt-0.5 h-4 w-4 shrink-0 fill-current text-primary" />
            <span className="sr-only">Starred</span>
          </>
        )}
      </div>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 ps-6">
        {item.difficulty && <DifficultyBadge difficulty={item.difficulty} />}
        {item.category && (
          <span className={CHIP}>
            <Folder aria-hidden className="h-3.5 w-3.5" />
            {item.category}
          </span>
        )}
        {item.solved_at && !isOpen(item.status) && (
          <span className={CHIP}>
            <CalendarCheck aria-hidden className="h-3.5 w-3.5" />
            Solved {formatRevisionDate(new Date(item.solved_at))}
          </span>
        )}
        {showRevision && (
          <span className={cn(CHIP, (revision.phase === "overdue" || revision.phase === "due") && "font-medium text-foreground")}>
            <RotateCcw aria-hidden className="h-3.5 w-3.5" />
            {revision.label}
          </span>
        )}
      </div>
      <TopicStatusSelect item={item} />
    </div>
  );
}
