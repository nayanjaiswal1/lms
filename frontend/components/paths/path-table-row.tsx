"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { useSyncExternalStore, useTransition } from "react";
import { Check, Circle, ExternalLink, RotateCcw, Star, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { DifficultyBadge } from "@/components/paths/difficulty-badge";
import { ModuleIcon, resourceHref } from "@/components/paths/module-meta";
import { RevisionChip } from "@/components/paths/revision-chip";
import { cn } from "@/lib/utils";
import { useOptimisticItem, usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { deletePathItemAction } from "@/lib/paths/actions";
import { claimScroll, getLastOpened, setLastOpened, subscribeLastOpened } from "@/lib/paths/last-opened";
import { pathRowId } from "@/lib/paths/row-id";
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

export const STATUS_CLASS: Record<ProgressStatus, string> = {
  todo: "text-muted-foreground border-border",
  done: "text-primary border-primary bg-primary/10",
  revisit: "text-warning border-warning bg-warning/10",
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
  const isLastOpened = useSyncExternalStore(
    subscribeLastOpened,
    () => getLastOpened(pathId) === serverItem.id,
    () => false,
  );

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

  const showCategory = Boolean(item.category) && !hideCategory;
  const showRevision = tracked && item.status !== "todo" && Boolean(item.solved_at);

  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- role/tabIndex/onKeyDown below already make this a real keyboard-operable button; jsx-a11y can't resolve the conditional `role` expression statically.
    <li
      aria-current={onSelect && isActive ? "true" : undefined}
      className={cn(
        "flex items-center gap-2.5 px-3 py-2",
        onSelect && "cursor-pointer",
        isActive && "ring-1 ring-inset ring-primary bg-primary/5",
        isLastOpened && !isActive && "ring-1 ring-inset ring-primary/40 bg-primary/5",
      )}
      id={pathRowId(item.id)}
      ref={(el) => {
        // after a reload or back navigation, bring the row you left from into view (once per page load)
        if (el && isLastOpened && claimScroll(pathId)) el.scrollIntoView({ block: "center" });
      }}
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
          "touch-target-dense lg:h-8 lg:w-8 rounded-full border shrink-0",
          STATUS_CLASS[item.status],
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
            {item.external_url ? (
              <a
                className="flex w-full min-w-0 items-center gap-1.5 text-sm font-medium text-foreground hover:text-primary"
                href={item.external_url}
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
          <div className="flex shrink-0 items-center gap-2">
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
        {(showCategory || tracked) && (
          // the revision text ends the category line, under the difficulty badge. min-h-3 keeps the line when the text
          // appears or goes (ticking a problem), so the row never changes height; leading-none keeps the gaps even.
          <div className="mt-1.5 flex min-h-3 items-center justify-between gap-2 leading-none">
            {showCategory ? <p className="min-w-0 truncate text-xs text-muted-foreground">{item.category}</p> : <span />}
            {showRevision && <RevisionChip item={item} />}
          </div>
        )}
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
