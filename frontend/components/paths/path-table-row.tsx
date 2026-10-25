"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { useTransition } from "react";
import { Check, Circle, ExternalLink, RotateCcw, Star, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { ModuleIcon, resourceHref } from "@/components/paths/module-meta";
import { RevisionChip } from "@/components/paths/revision-chip";
import { cn } from "@/lib/utils";
import { useOptimisticItem, usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { deletePathItemAction } from "@/lib/paths/actions";
import type { ProgressStatus, PathItem } from "@/lib/server/paths";

interface PathTableRowProps {
  pathId: string;
  item: PathItem;
  isOwner: boolean;
  isEditMode: boolean;
  isActive?: boolean;
  /** The group header already names the category, so the row skips it. */
  hideCategory?: boolean;
  onSelect?: (itemId: string) => void;
}

export function pathRowId(itemId: string): string {
  return `path-row-${itemId}`;
}

const NEXT_STATUS: Record<ProgressStatus, ProgressStatus> = {
  todo: "done",
  done: "revisit",
  revisit: "todo",
};

const STATUS_ICON: Record<ProgressStatus, typeof Check> = {
  todo: Circle,
  done: Check,
  revisit: RotateCcw,
};

const STATUS_LABEL: Record<ProgressStatus, string> = {
  todo: "Mark as solved",
  done: "Mark for revision",
  revisit: "Mark as unsolved",
};

const STATUS_CLASS: Record<ProgressStatus, string> = {
  todo: "text-muted-foreground border-border",
  done: "text-success border-success bg-success/10",
  revisit: "text-warning border-warning bg-warning/10",
};

export const DIFFICULTY_CLASS: Record<string, string> = {
  easy: "bg-success/10 text-success border-success/20",
  medium: "bg-warning/10 text-warning border-warning/20",
  hard: "bg-destructive/10 text-destructive border-destructive/20",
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
  const item = useOptimisticItem(serverItem);
  const { tracked } = usePathCaps();
  const StatusIcon = STATUS_ICON[item.status];
  const resource = tracked ? resourceHref(item) : null;

  function cycleStatus(e: React.MouseEvent) {
    e.stopPropagation();
    // browser-kept progress has no revision step: just done / not done
    const next = tracked ? NEXT_STATUS[item.status] : item.status === "done" ? "todo" : "done";
    queue.enqueue(item.topic_tag, { type: "status", status: next });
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

  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- role/tabIndex/onKeyDown below already make this a real keyboard-operable button; jsx-a11y can't resolve the conditional `role` expression statically.
    <li
      aria-current={onSelect && isActive ? "true" : undefined}
      className={cn(
        "flex items-center gap-3 px-3 py-3",
        onSelect && "cursor-pointer",
        isActive && "ring-1 ring-inset ring-primary bg-primary/5",
      )}
      id={onSelect ? pathRowId(item.id) : undefined}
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
        aria-label={STATUS_LABEL[item.status]}
        className={cn(
          "touch-target flex items-center justify-center rounded-full border shrink-0",
          STATUS_CLASS[item.status],
        )}
        type="button"
        variant="unstyled"
        onClick={cycleStatus}
      >
        <StatusIcon aria-hidden className="h-4 w-4" />
      </Button>

      {tracked && (
      <Button
        aria-label={item.is_starred ? "Unstar" : "Star"}
        aria-pressed={item.is_starred}
        className={cn(
          "touch-target shrink-0 text-muted-foreground hover:text-primary",
          item.is_starred && "text-primary",
        )}
        type="button"
        variant="unstyled"
        onClick={toggleStarred}
      >
        <Star aria-hidden className={cn("h-4 w-4", item.is_starred && "fill-current")} />
      </Button>
      )}

      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <div className="flex items-center gap-2">
          <div className="min-w-0 flex-1">
            {item.external_url ? (
              <a
                className="flex w-full min-w-0 items-center gap-1.5 text-sm font-medium text-foreground hover:text-primary"
                href={item.external_url}
                rel="noopener noreferrer"
                target="_blank"
                onClick={(e) => e.stopPropagation()}
              >
                <span className="truncate">{item.title}</span>
                <ExternalLink aria-hidden className="h-3 w-3 shrink-0" />
              </a>
            ) : (
              <p className="text-sm font-medium text-foreground truncate">{item.title}</p>
            )}
          </div>
          <div className="flex shrink-0 items-center gap-2">
            {item.item_type && <ModuleIcon className="h-3.5 w-3.5 shrink-0 text-muted-foreground" item={item} />}
            {item.estimated_minutes ? <span className="text-xs text-muted-foreground">{item.estimated_minutes} min</span> : null}
            {item.difficulty && (
              <Badge className={DIFFICULTY_CLASS[item.difficulty]} variant="outline">
                {item.difficulty}
              </Badge>
            )}
            {tracked && <RevisionChip item={item} />}
          </div>
        </div>
        {item.description && <p className="text-xs text-muted-foreground">{item.description}</p>}
        {item.resource_title &&
          (resource ? (
            <Link className="ai-badge inline-flex w-fit items-center gap-1 text-xs" href={resource} onClick={(e) => e.stopPropagation()}>
              <ExternalLink aria-hidden className="h-3 w-3" />
              {item.resource_title}
            </Link>
          ) : (
            <Badge className="w-fit" variant="outline">{item.resource_title}</Badge>
          ))}
        {item.category && !hideCategory && <p className="truncate text-xs text-muted-foreground">{item.category}</p>}
      </div>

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
  );
}
