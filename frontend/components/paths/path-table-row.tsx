"use client";

import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useOptimistic, useState, useTransition } from "react";
import { Check, Circle, ExternalLink, Pencil, RotateCcw, Star, Trash2 } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { DifficultyBadge } from "@/components/paths/difficulty-badge";
import { ModuleIcon, resourceHref } from "@/components/paths/module-meta";
import { PathItemEditDialog } from "@/components/paths/path-item-edit-dialog";
import { BuddyMarks } from "@/components/paths/buddy-marks";
import { RevisionChip } from "@/components/paths/revision-chip";
import { cn } from "@/lib/utils";
import { useOptimisticItem, usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { deletePathItemAction } from "@/lib/paths/actions";
import { LAST_OPENED_ROW, scrollIfLastOpened, setLastOpened, useLastOpenedId } from "@/lib/paths/last-opened";
import { applyItemPatch, dueLabel, safeHref } from "@/lib/paths/plan";
import { useToday } from "@/lib/paths/use-today";
import { checkClickOp, checkState, type CheckState } from "@/lib/paths/check-state";
import { pathRowId } from "@/lib/paths/row-id";
import { PATH_SOLVED_ELSEWHERE } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import type { PathItem } from "@/lib/server/paths";

interface PathTableRowProps {
  pathId: string;
  item: PathItem;
  isOwner: boolean;
  isEditMode: boolean;
  isActive?: boolean;
  hideCategory?: boolean;
  onSelect?: (itemId: string) => void;
}

const STATUS_ICON: Record<CheckState, typeof Check> = {
  todo: Circle,
  done: Check,
  due: RotateCcw,
};

const STATUS_LABEL: Record<CheckState, string> = {
  todo: "Mark as solved",
  done: "Mark as unsolved",
  due: "Log today's revision",
};

export const STATUS_CLASS: Record<CheckState, string> = {
  todo: "text-muted-foreground border-border",
  done: "text-primary border-primary bg-primary/10",
  due: "text-foreground border-primary border-dashed bg-background font-medium",
};

export function PathTableRow({
  pathId,
  item: serverItem,
  isOwner,
  isEditMode,
  isActive,
  hideCategory,
  onSelect,
}: PathTableRowProps) {
  const [isPending, startTransition] = useTransition();
  const queue = useProgressQueue();
  const [editing, setEditing] = useState(false);
  const today = useToday();
  const synced = useOptimisticItem(serverItem);
  const [item, applyEdit] = useOptimistic(synced, (current, patch: Partial<PathItem>) => applyItemPatch(current, patch));
  const { tracked } = usePathCaps();
  const { intervals } = useRevisionSchedule();
  const check = checkState(item, intervals, today);
  const StatusIcon = STATUS_ICON[check];
  const resource = tracked ? resourceHref(item) : null;
  const isLastOpened = useLastOpenedId(pathId) === serverItem.id;

  function cycleStatus(e: React.MouseEvent) {
    e.stopPropagation();
    queue.enqueue(item.topic_tag, checkClickOp(check, tracked));
  }

  function remove(e: React.MouseEvent) {
    e.stopPropagation();
    startTransition(async () => {
      await deletePathItemAction(pathId, item.id);
    });
  }

  function toggleStarred(e: React.MouseEvent) {
    e.stopPropagation();
    queue.enqueue(item.topic_tag, { type: "starred", starred: !item.is_starred });
  }

  const showCategory = Boolean(item.category) && !hideCategory;
  const showRevision = tracked && item.status !== "todo" && Boolean(item.solved_at);

  return (
    <>
    {/*oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- role/tabIndex/onKeyDown below already make this a real keyboard-operable button; jsx-a11y can't resolve the conditional `role` expression statically. */}
    <li
      aria-current={onSelect && isActive ? "true" : undefined}
      className={cn(
        "defer-render flex items-center gap-2.5 px-3 py-2",
        onSelect && "cursor-pointer",
        isActive && "ring-1 ring-inset ring-primary bg-primary/5",
        isLastOpened && !isActive && LAST_OPENED_ROW,
      )}
      id={pathRowId(item.id)}
      ref={(el) => scrollIfLastOpened(el, pathId, isLastOpened)}
      role={onSelect ? "button" : undefined}
      tabIndex={onSelect ? 0 : undefined}
      onClick={onSelect ? () => onSelect(item.id) : undefined}
      onKeyDown={
        onSelect
          ? (e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                onSelect(item.id);
              }
            }
          : undefined
      }
    >
      <Button
        aria-label={item.solved_elsewhere ? PATH_SOLVED_ELSEWHERE.action : STATUS_LABEL[check]}
        className={cn(
          "touch-target-dense lg:h-8 lg:w-8 rounded-full border shrink-0",
          STATUS_CLASS[check],
        )}
        type="button"
        variant="unstyled"
        onClick={cycleStatus}
      >
        <StatusIcon aria-hidden className="h-4 w-4 lg:h-3.5 lg:w-3.5" />
      </Button>

      <div className="flex min-w-0 flex-1 flex-col pl-1 leading-tight">
        <div className="flex items-center gap-2">
          <div className="min-w-0 flex-1">
            {safeHref(item.external_url) ? (
              <a
                className="flex w-full min-w-0 items-center gap-1.5 text-sm font-medium text-foreground hover:text-primary"
                href={safeHref(item.external_url)}
                rel="noopener noreferrer"
                target="_blank"
                onClick={(e) => {
                  e.stopPropagation();
                  setLastOpened(pathId, serverItem.id);
                }}
              >
                <span className="truncate">{item.title}</span>
                <ExternalLink aria-hidden className="h-3 w-3 shrink-0" />
              </a>
            ) : (
              <p className="text-sm font-medium text-foreground truncate" title={item.title}>{item.title}</p>
            )}
          </div>
          <div className="-my-1.5 flex shrink-0 items-center gap-2">
            {item.item_type && <ModuleIcon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" item={item} />}
            {item.estimated_minutes ? <span className="text-xs text-muted-foreground">{item.estimated_minutes} min</span> : null}
            {item.difficulty && <DifficultyBadge difficulty={item.difficulty} />}
            {tracked && (
              <Button
                aria-label={item.is_starred ? "Unstar" : "Star"}
                aria-pressed={item.is_starred}
                className={cn(
                  "relative ml-1 h-4 w-4 shrink-0 text-muted-foreground after:absolute after:-inset-2.5 hover:text-primary",
                  item.is_starred && "text-primary",
                )}
                type="button"
                variant="unstyled"
                onClick={toggleStarred}
              >
                <Star aria-hidden className={cn("h-4 w-4", item.is_starred && "fill-current")} />
              </Button>
            )}
            {tracked && <BuddyMarks topicTag={item.topic_tag} />}
          </div>
        </div>
        {item.description && <p className="text-xs text-muted-foreground">{item.description}</p>}
        {item.solved_elsewhere && (
          <Badge className="mt-1 w-fit" variant="outline">{PATH_SOLVED_ELSEWHERE.badge}</Badge>
        )}
        {item.also_in && item.also_in.length > 0 && (
          <p className="mt-1 flex flex-wrap items-center gap-1 text-xs text-muted-foreground">
            <span>Also in</span>
            {item.also_in.map((p) => (
              <Link className="rounded border px-1.5 py-0.5 hover:text-foreground" href={ROUTES.learningPath(p.slug)} key={p.slug}>
                {p.name}
              </Link>
            ))}
          </p>
        )}
        {(typeof item.day_offset === "number" || item.cue_text) && (
          <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            {typeof item.day_offset === "number" && <Badge variant="outline">Day {item.day_offset + 1}</Badge>}
            {item.due_on && item.status !== "done" && today && <span>{dueLabel(item.due_on, today)}</span>}
            {item.cue_text && <span className="min-w-0 break-words">{item.cue_text}</span>}
          </div>
        )}
        {item.resource_title &&
          (resource ? (
            <Link className="ai-badge inline-flex w-fit items-center gap-1 text-xs" href={resource} onClick={(e) => { e.stopPropagation(); setLastOpened(pathId, serverItem.id); }}>
              <ExternalLink aria-hidden className="h-3 w-3" />
              {item.resource_title}
            </Link>
          ) : (
            <Badge className="w-fit" variant="outline">{item.resource_title}</Badge>
          ))}
        {(showCategory || tracked) && (
          <div className="mt-1.5 flex min-h-3 items-center justify-between gap-2 leading-none">
            {showCategory ? <p className="min-w-0 truncate text-xs text-muted-foreground">{item.category}</p> : <span />}
            {showRevision && <RevisionChip item={item} />}
          </div>
        )}
      </div>

      {isOwner && isEditMode && (
        <Button
          aria-label={`Edit ${item.title}`}
          className="touch-target shrink-0 text-muted-foreground hover:text-foreground"
          type="button"
          variant="unstyled"
          onClick={(e) => {
            e.stopPropagation();
            setEditing(true);
          }}
        >
          <Pencil aria-hidden className="h-4 w-4" />
        </Button>
      )}
      {isOwner && isEditMode && (
        <Button
          aria-label={`Delete ${item.title}`}
          className="touch-target shrink-0 text-muted-foreground hover:text-destructive"
          disabled={isPending}
          type="button"
          variant="unstyled"
          onClick={remove}
        >
          <Trash2 aria-hidden className="h-4 w-4" />
        </Button>
      )}
    </li>
    {editing && <PathItemEditDialog item={item} pathId={pathId} onClose={() => setEditing(false)} onOptimistic={applyEdit} />}
    </>
  );
}
