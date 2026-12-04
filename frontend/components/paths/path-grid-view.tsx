"use client";

import { useCallback, useMemo } from "react";
import dynamic from "next/dynamic";
import { GroupAccordion } from "@/components/paths/group-accordion";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { useGridRowReveal } from "@/hooks/use-grid-row-reveal";
import { setLastOpened, useClearLastOpenedOnClick } from "@/lib/paths/last-opened";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import type { GroupMeta, PathItem } from "@/lib/server/paths";
import { redundantColumns } from "@/lib/paths/grid";
import { groupItems, type GroupBy } from "@/lib/paths/group-items";

const PathGridTable = dynamic(() => import("@/components/paths/path-grid-table"), {
  ssr: false,
  loading: () => <Skeleton className="h-96 w-full" />,
});

interface PathGridViewProps {
  items: PathItem[];
  groupBy: GroupBy;
  /** Active status filters (`done`, `revisit`, `starred`). */
  filters: string[];
  /** The path's `group_meta`, for the group icons. */
  groupMeta?: Record<string, GroupMeta>;
}

export function PathGridView({ items, groupBy, filters, groupMeta }: PathGridViewProps) {
  const hiddenColumns = useMemo(() => redundantColumns(groupBy, filters), [groupBy, filters]);
  const { pathId } = useRevisionSchedule();
  // A finder link (`#path-row-<id>`): highlight the row like a last-opened one (until the next click) and scroll to it.
  const highlight = useCallback((itemId: string) => setLastOpened(pathId, itemId), [pathId]);
  useClearLastOpenedOnClick(pathId);
  const reveal = useGridRowReveal(items, highlight);
  if (items.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">This path has no problems yet.</p>;
  }
  if (groupBy !== "none") {
    // One grid per group: the page scrolls, each group collapses like in the list view.
    return (
      <GroupAccordion groups={groupItems(items, groupBy, groupMeta)}>
        {(groupRows) => <PathGridTable hiddenColumns={hiddenColumns} items={groupRows} reveal={reveal} />}
      </GroupAccordion>
    );
  }
  // Same natural height and page scroll as a group, so switching Group by never resizes the table.
  return <PathGridTable hiddenColumns={hiddenColumns} items={items} reveal={reveal} />;
}
