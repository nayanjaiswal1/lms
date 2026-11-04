"use client";

import { useCallback, useMemo, useState } from "react";
import "@/vendor/notion-table/notion-table";
import type { Avatar, CellChangeDetail, CellClickDetail, NotionTable } from "@/vendor/notion-table/notion-table";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { useBuddyMarks } from "@/components/paths/buddy-marks-context";
import { useOptimisticItems, usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { RevisionPanel } from "@/components/paths/revision-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { gridColumns, STARRED_LABEL, STATUS_BY_LABEL, toGridRows, type GridRow } from "@/lib/paths/grid";
import { useToday } from "@/lib/paths/use-today";
import { claimScroll, getLastOpened, setLastOpened, useLastOpenedId } from "@/lib/paths/last-opened";
import type { PathItem } from "@/lib/server/paths";

interface PathGridTableProps {
  items: PathItem[];
  /** Column keys to leave out (already stated by the active grouping/filter). */
  hiddenColumns: string[];
}

/** The revision cell that was clicked: which problem, and where the cell is on screen. */
interface PanelTarget {
  topicTag: string;
  rect: DOMRect;
}

export default function PathGridTable({ items, hiddenColumns }: PathGridTableProps) {
  const { intervals, pathId } = useRevisionSchedule();
  const queue = useProgressQueue();
  const { tracked } = usePathCaps();
  const { show: showBuddies, marksFor } = useBuddyMarks();
  const [target, setTarget] = useState<PanelTarget | null>(null);
  // The problems with their queued (not yet saved) changes applied, so a click shows its result at once.
  const live = useOptimisticItems(items);
  // The element edits `rows` in place, so the array must stay stable across renders. It is also only replaced when
  // what the rows show changes: a save, or the refreshed page data after it, usually repeats what the click
  // already put on screen, and rebuilding the table for that is what made it flicker.
  const lastOpenedId = useLastOpenedId(pathId);
  const today = useToday();
  const buddyAvatars = useMemo(
    () => (tag: string): Avatar[] =>
      showBuddies ? marksFor(tag).map((m) => ({ initial: m.name.slice(0, 1).toUpperCase(), title: m.label, variant: m.kind === "done" ? "solid" : "outline" })) : [],
    [showBuddies, marksFor],
  );
  const next = useMemo(() => toGridRows(live, intervals, lastOpenedId, today, buddyAvatars), [live, intervals, lastOpenedId, today, buddyAvatars]);
  const shown = useMemo(() => JSON.stringify(next), [next]);
  // eslint-disable-next-line react-hooks/exhaustive-deps -- keyed on what is shown (`shown`), not on `next`'s identity
  const rows = useMemo(() => next, [shown]);
  const columns = useMemo(() => gridColumns(items, hiddenColumns, tracked), [items, hiddenColumns, tracked]);

  const bind = useCallback(
    (el: NotionTable | null) => {
      if (!el) return;
      const onCellChange = (e: CustomEvent<CellChangeDetail>) => {
        const { row, key, value } = e.detail;
        const { topicTag } = row as GridRow;
        if (key === "status" && STATUS_BY_LABEL[String(value)]) {
          queue.enqueue(topicTag, { type: "status", status: STATUS_BY_LABEL[String(value)] });
        } else if (key === "starred") {
          queue.enqueue(topicTag, { type: "starred", starred: value === STARRED_LABEL });
        }
      };
      const onCellClick = (e: CustomEvent<CellClickDetail>) => {
        if (e.detail.key === "revision") setTarget({ topicTag: (e.detail.row as GridRow).topicTag, rect: e.detail.rect });
      };
      // The Problem link lives inside the table's shadow DOM: remember which problem it opened, matched by its URL.
      const onLinkOpen = (e: Event) => {
        const link = e.composedPath().find((n): n is HTMLAnchorElement => n instanceof HTMLAnchorElement);
        const opened = link && items.find((i) => i.external_url === link.href);
        if (opened) setLastOpened(pathId, opened.id);
      };
      // After a reload or back navigation, bring the row you left from into view (once per page load).
      const leftFrom = getLastOpened(pathId);
      const at = leftFrom ? items.findIndex((i) => i.id === leftFrom) : -1;
      if (at >= 0 && claimScroll(pathId)) {
        requestAnimationFrame(() => el.shadowRoot?.querySelectorAll(".body .row")[at]?.scrollIntoView({ block: "center" }));
      }
      const ac = new AbortController();
      el.addEventListener("click", onLinkOpen, { signal: ac.signal });
      el.addEventListener("auxclick", onLinkOpen, { signal: ac.signal });
      el.addEventListener("cell-change", onCellChange, { signal: ac.signal });
      el.addEventListener("cell-click", onCellClick, { signal: ac.signal });
      return () => ac.abort();
    },
    [queue, items, pathId],
  );

  // Read from the live items on every render, so the panel shows the result of each action as soon as the page refreshes.
  const targetItem = target ? live.find((i) => i.topic_tag === target.topicTag) : undefined;

  // text-sm is set here, not inherited: a grouped table sits in accordion content (text-sm) and an ungrouped one does not,
  // which made rows and text a different size between the two.
  return (
    <div className="text-sm">
      <notion-table readonly aria-label="Path problems" columns={columns} ref={bind} rows={rows} />
      {target && targetItem && targetItem.status !== "todo" && (
        <Popover open onOpenChange={(open) => !open && setTarget(null)}>
          <PopoverAnchor asChild>
            <span
              aria-hidden
              className="popover-anchor"
              style={
                {
                  "--x": `${target.rect.left}px`,
                  "--y": `${target.rect.top}px`,
                  "--w": `${target.rect.width}px`,
                  "--h": `${target.rect.height}px`,
                } as React.CSSProperties
              }
            />
          </PopoverAnchor>
          <PopoverContent align="start" className="max-h-112 w-80 overflow-y-auto">
            <RevisionPanel item={targetItem} />
          </PopoverContent>
        </Popover>
      )}
    </div>
  );
}
