"use client";

import { useCallback, useMemo } from "react";
import dynamic from "next/dynamic";
import { Loader2 } from "lucide-react";
import { GroupAccordion } from "@/components/paths/group-accordion";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { useGridRowReveal } from "@/hooks/use-grid-row-reveal";
import { setLastOpened, useClearLastOpenedOnClick } from "@/lib/paths/last-opened";
import type { GroupMeta, PathItem } from "@/lib/server/paths";
import { redundantColumns } from "@/lib/paths/grid";
import { groupItems, type GroupBy } from "@/lib/paths/group-items";

const SKELETON_ROWS = ["a", "b", "c", "d", "e"];

function GridLoading() {
  return (
    <output aria-busy="true" className="flex flex-col gap-2 bg-background p-3">
      <span className="flex items-center gap-2 text-xs text-muted-foreground">
        <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" />
        Loading problems…
      </span>
      {SKELETON_ROWS.map((key) => (
        <span aria-hidden className="flex items-center gap-3" key={key}>
          <span className="skeleton h-4 w-4 shrink-0 rounded-sm" />
          <span className="skeleton h-4 flex-1" />
          <span className="skeleton h-4 w-16 shrink-0" />
        </span>
      ))}
    </output>
  );
}

const PathGridTable = dynamic(() => import("@/components/paths/path-grid-table"), {
  ssr: false,
  loading: GridLoading,
});

interface PathGridViewProps {
  items: PathItem[];
  groupBy: GroupBy;
  filters: string[];
  groupMeta?: Record<string, GroupMeta>;
}

export function PathGridView({ items, groupBy, filters, groupMeta }: PathGridViewProps) {
  const hiddenColumns = useMemo(() => redundantColumns(groupBy, filters), [groupBy, filters]);
  const { pathId } = useRevisionSchedule();
  const highlight = useCallback((itemId: string) => setLastOpened(pathId, itemId), [pathId]);
  useClearLastOpenedOnClick(pathId);
  const reveal = useGridRowReveal(items, highlight);
  if (items.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">This path has no problems yet.</p>;
  }
  if (groupBy !== "none") {
    return (
      <GroupAccordion groups={groupItems(items, groupBy, groupMeta)}>
        {(groupRows, group) => <PathGridTable hiddenColumns={hiddenColumns} items={groupRows} label={`${group.label} problems`} reveal={reveal} />}
      </GroupAccordion>
    );
  }
  return <PathGridTable hiddenColumns={hiddenColumns} items={items} reveal={reveal} />;
}
