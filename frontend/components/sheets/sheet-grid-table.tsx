"use client";

import { useCallback, useMemo, useState } from "react";
import "@/vendor/notion-table/notion-table";
import type { CellChangeDetail, CellClickDetail, NotionTable } from "@/vendor/notion-table/notion-table";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { RevisionPanel } from "@/components/sheets/revision-panel";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import { updateProgressAction, updateProgressStarredAction } from "@/lib/sheets/actions";
import { gridColumns, STARRED_LABEL, STATUS_BY_LABEL, toGridRows, type GridRow } from "@/lib/sheets/grid";
import type { SheetItem } from "@/lib/server/sheets";

interface SheetGridTableProps {
  sheetId: string;
  items: SheetItem[];
  /** Column keys to leave out (already stated by the active grouping/filter). */
  hiddenColumns: string[];
}

/** The revision cell that was clicked: which problem, and where the cell is on screen. */
interface PanelTarget {
  topicTag: string;
  rect: DOMRect;
}

export default function SheetGridTable({ sheetId, items, hiddenColumns }: SheetGridTableProps) {
  const { intervals } = useRevisionSchedule();
  const [target, setTarget] = useState<PanelTarget | null>(null);
  // The element edits `rows` in place, so the array must stay stable across renders.
  const rows = useMemo(() => toGridRows(items, intervals), [items, intervals]);
  const columns = useMemo(() => gridColumns(items, hiddenColumns), [items, hiddenColumns]);

  const bind = useCallback(
    (el: NotionTable | null) => {
      if (!el) return;
      const onCellChange = (e: CustomEvent<CellChangeDetail>) => {
        const { row, key, value } = e.detail;
        const { topicTag } = row as GridRow;
        if (key === "status" && STATUS_BY_LABEL[String(value)]) {
          void updateProgressAction(topicTag, STATUS_BY_LABEL[String(value)], sheetId);
        } else if (key === "starred") {
          void updateProgressStarredAction(topicTag, value === STARRED_LABEL);
        }
      };
      const onCellClick = (e: CustomEvent<CellClickDetail>) => {
        if (e.detail.key === "revision") setTarget({ topicTag: (e.detail.row as GridRow).topicTag, rect: e.detail.rect });
      };
      const ac = new AbortController();
      el.addEventListener("cell-change", onCellChange, { signal: ac.signal });
      el.addEventListener("cell-click", onCellClick, { signal: ac.signal });
      return () => ac.abort();
    },
    [sheetId],
  );

  // Read from the live items on every render, so the panel shows the result of each action as soon as the page refreshes.
  const targetItem = target ? items.find((i) => i.topic_tag === target.topicTag) : undefined;

  // text-sm is set here, not inherited: a grouped table sits in accordion content (text-sm) and an ungrouped one does not,
  // which made rows and text a different size between the two.
  return (
    <div className="text-sm">
      <notion-table readonly aria-label="Sheet problems" columns={columns} ref={bind} rows={rows} />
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
