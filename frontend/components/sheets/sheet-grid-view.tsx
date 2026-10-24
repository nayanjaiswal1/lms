"use client";

import { useMemo } from "react";
import dynamic from "next/dynamic";
import { GroupAccordion } from "@/components/sheets/group-accordion";
import { Skeleton } from "@/components/ui/skeleton";
import type { SheetItem } from "@/lib/server/sheets";
import { redundantColumns } from "@/lib/sheets/grid";
import { groupItems, type GroupBy } from "@/lib/sheets/group-items";

const SheetGridTable = dynamic(() => import("@/components/sheets/sheet-grid-table"), {
  ssr: false,
  loading: () => <Skeleton className="h-96 w-full" />,
});

interface SheetGridViewProps {
  sheetId: string;
  items: SheetItem[];
  groupBy: GroupBy;
  /** Active status filters (`done`, `revisit`, `starred`). */
  filters: string[];
}

export function SheetGridView({ sheetId, items, groupBy, filters }: SheetGridViewProps) {
  const hiddenColumns = useMemo(() => redundantColumns(groupBy, filters), [groupBy, filters]);
  if (items.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">This sheet has no problems yet.</p>;
  }
  if (groupBy !== "none") {
    // One grid per group: the page scrolls, each group collapses like in the list view.
    return (
      <GroupAccordion groups={groupItems(items, groupBy)}>
        {(groupRows) => <SheetGridTable hiddenColumns={hiddenColumns} items={groupRows} sheetId={sheetId} />}
      </GroupAccordion>
    );
  }
  // Same natural height and page scroll as a group, so switching Group by never resizes the table.
  return <SheetGridTable hiddenColumns={hiddenColumns} items={items} sheetId={sheetId} />;
}
