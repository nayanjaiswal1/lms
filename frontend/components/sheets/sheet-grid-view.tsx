"use client";

import dynamic from "next/dynamic";
import { GroupAccordion } from "@/components/sheets/group-accordion";
import { Skeleton } from "@/components/ui/skeleton";
import type { SheetItem } from "@/lib/server/sheets";
import { groupItems, type GroupBy } from "@/lib/sheets/group-items";

const SheetGridTable = dynamic(() => import("@/components/sheets/sheet-grid-table"), {
  ssr: false,
  loading: () => <Skeleton className="h-96 w-full" />,
});

interface SheetGridViewProps {
  sheetId: string;
  items: SheetItem[];
  groupBy: GroupBy;
}

export function SheetGridView({ sheetId, items, groupBy }: SheetGridViewProps) {
  if (items.length === 0) {
    return <p className="py-6 text-center text-sm text-muted-foreground">This sheet has no problems yet.</p>;
  }
  if (groupBy !== "none") {
    // One grid per group: the page scrolls, each group collapses like in the list view.
    return (
      <GroupAccordion groups={groupItems(items, groupBy)}>
        {(groupRows) => <SheetGridTable items={groupRows} sheetId={sheetId} />}
      </GroupAccordion>
    );
  }
  return (
    <div className="h-[calc(100dvh-12rem)] min-h-[420px] overflow-y-auto">
      <SheetGridTable items={items} sheetId={sheetId} />
    </div>
  );
}
