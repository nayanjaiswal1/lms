"use client";

import { useCallback, useMemo, useRef, useState } from "react";
import type { RevealRequest } from "@/hooks/use-grid-row-reveal";
import "@/vendor/notion-table/notion-table";
import type { Avatar, CellChangeDetail, CellClickDetail, NotionTable, RowClickDetail } from "@/vendor/notion-table/notion-table";
import type { JSONContent } from "@tiptap/react";
import { PathNoteEditor } from "@/components/paths/path-note-editor";
import { useRowNotes } from "@/components/paths/use-row-notes";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { useBuddyMarks } from "@/components/paths/buddy-marks-context";
import { useOptimisticItems, usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { RevisionPanel } from "@/components/paths/revision-panel";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { gridColumns, noteSlot, STARRED_LABEL, toGridRows, type GridRow } from "@/lib/paths/grid";
import { checkClickOp } from "@/lib/paths/check-state";
import { useToday } from "@/lib/paths/use-today";
import { claimScroll, getLastOpened, setLastOpened, useLastOpenedId } from "@/lib/paths/last-opened";
import type { PathItem } from "@/lib/server/paths";

interface PathGridTableProps {
  items: PathItem[];
  /** Column keys to leave out (already stated by the active grouping/filter). */
  hiddenColumns: string[];
  /** A finder jump: scroll to the item's row if this table holds it. */
  reveal?: RevealRequest | null;
}

/** The revision cell that was clicked: which problem, and where the cell is on screen. */
interface PanelTarget {
  topicTag: string;
  rect: DOMRect;
}

const EMPTY_NOTE: JSONContent = { type: "doc", content: [{ type: "paragraph" }] };

export default function PathGridTable({ items, hiddenColumns, reveal }: PathGridTableProps) {
  const { intervals, pathId } = useRevisionSchedule();
  const queue = useProgressQueue();
  const { tracked } = usePathCaps();
  const { show: showBuddies, marksFor } = useBuddyMarks();
  const [target, setTarget] = useState<PanelTarget | null>(null);
  const notes = useRowNotes();
  const toggleNote = notes.toggle;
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
  const next = useMemo(() => toGridRows(live, intervals, lastOpenedId, today, buddyAvatars, notes.open), [live, intervals, lastOpenedId, today, buddyAvatars, notes.open]);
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
        if (key === "status") {
          // the box cycles on its own, but what a click does depends on the problem: solve, un-solve, or log a due revision
          queue.enqueue(topicTag, checkClickOp((row as GridRow).check, tracked));
        } else if (key === "starred") {
          queue.enqueue(topicTag, { type: "starred", starred: value === STARRED_LABEL });
        }
      };
      const onCellClick = (e: CustomEvent<CellClickDetail>) => {
        if (e.detail.key === "revision") setTarget({ topicTag: (e.detail.row as GridRow).topicTag, rect: e.detail.rect });
      };
      // A click on the rest of a row opens its note editor under it (not on the Problem link, which opens the problem).
      const onRowClick = (e: CustomEvent<RowClickDetail>) => {
        if (!tracked || e.composedPath().some((n) => n instanceof HTMLAnchorElement)) return;
        toggleNote((e.detail.row as GridRow).topicTag);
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
      el.addEventListener("row-click", onRowClick, { signal: ac.signal });
      return () => ac.abort();
    },
    [queue, items, pathId, tracked, toggleNote],
  );

  // Read from the live items on every render, so the panel shows the result of each action as soon as the page refreshes.
  const targetItem = target ? live.find((i) => i.topic_tag === target.topicTag) : undefined;

  // Scroll to a finder-jump row once per request (`items` changes identity on every render, so remember what was handled).
  const handledReveal = useRef(0);
  const scrollToReveal = useCallback(
    (el: HTMLElement | null) => {
      if (!el || !reveal || reveal.n === handledReveal.current) return;
      const at = items.findIndex((i) => i.id === reveal.itemId);
      if (at < 0) return;
      handledReveal.current = reveal.n;
      // two frames: the group may have just opened and the element renders its rows after that
      requestAnimationFrame(() =>
        requestAnimationFrame(() =>
          el.querySelector("notion-table")?.shadowRoot?.querySelectorAll(".body .row")[at]?.scrollIntoView({ behavior: "smooth", block: "center" }),
        ),
      );
    },
    [reveal, items],
  );

  // text-sm is set here, not inherited: a grouped table sits in accordion content (text-sm) and an ungrouped one does not,
  // which made rows and text a different size between the two.
  return (
    <div className="text-sm" ref={scrollToReveal}>
      <notion-table readonly aria-label="Path problems" columns={columns} ref={bind} rows={rows}>
        {live
          .filter((i) => notes.open.has(i.topic_tag))
          .map((i) => (
            <div key={i.topic_tag} slot={noteSlot(i.topic_tag)}>
              <PathNoteEditor
                editable
                initialContent={notes.edited[i.topic_tag] ?? (i.notes?.content?.length ? i.notes : EMPTY_NOTE)}
                topicTag={i.topic_tag}
                onChange={(note) => notes.setNote(i.topic_tag, note)}
              />
            </div>
          ))}
      </notion-table>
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
