"use client";

import { useCallback, useMemo } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import "@/vendor/notion-table/notion-table";
import type { CellChangeDetail, NotionTable } from "@/vendor/notion-table/notion-table";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import {
  recordReviewAction,
  setNoRevisionAction,
  undoLastReviewAction,
  updateProgressAction,
  updateProgressStarredAction,
} from "@/lib/sheets/actions";
import {
  gridColumns,
  NO_REVISION_LABEL,
  revisionNumber,
  REVISED_LABEL,
  STARRED_LABEL,
  STATUS_BY_LABEL,
  toGridRows,
  type GridRow,
} from "@/lib/sheets/grid";
import type { ActionResult } from "@/lib/server/api";
import type { SheetItem } from "@/lib/server/sheets";

interface SheetGridTableProps {
  sheetId: string;
  items: SheetItem[];
  /** Column keys to leave out (already stated by the active grouping/filter). */
  hiddenColumns: string[];
}

export default function SheetGridTable({ sheetId, items, hiddenColumns }: SheetGridTableProps) {
  const { intervals } = useRevisionSchedule();
  const router = useRouter();
  // The element edits `rows` in place, so the array must stay stable across renders.
  const rows = useMemo(() => toGridRows(items, intervals), [items, intervals]);
  const columns = useMemo(() => gridColumns(items, hiddenColumns, intervals), [items, hiddenColumns, intervals]);

  // A rejected change toasts the reason and reloads the page data, so the checkbox the table flipped locally goes back.
  const saveRevision = useCallback(
    (request: Promise<ActionResult<SheetItem>>) => {
      void request.then((result) => {
        if (result.ok) return;
        toast.error(result.error ?? "Couldn't update the revision.");
        router.refresh();
      });
    },
    [router],
  );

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
        } else if (key === "skip") {
          saveRevision(setNoRevisionAction(topicTag, sheetId, value === NO_REVISION_LABEL));
        } else if (revisionNumber(key) !== null) {
          // Only the next step can be checked and only the latest done one unchecked (the others are locked).
          saveRevision(value === REVISED_LABEL ? recordReviewAction(topicTag, sheetId) : undoLastReviewAction(topicTag, sheetId));
        }
      };
      const ac = new AbortController();
      el.addEventListener("cell-change", onCellChange, { signal: ac.signal });
      return () => ac.abort();
    },
    [sheetId, saveRevision],
  );

  // text-sm is set here, not inherited: a grouped table sits in accordion content (text-sm) and an ungrouped one does not,
  // which made rows and text a different size between the two.
  return (
    <div className="text-sm">
      <notion-table readonly aria-label="Sheet problems" columns={columns} ref={bind} rows={rows} />
    </div>
  );
}
