"use client";

import { GroupAccordion } from "@/components/sheets/group-accordion";
import { SheetTableRow } from "@/components/sheets/sheet-table-row";
import type { ItemGroup } from "@/lib/sheets/group-items";

interface SheetItemGroupsProps {
  groups: ItemGroup[];
  sheetId: string;
  isOwner: boolean;
  isEditMode: boolean;
  activeItemId?: string | null;
  onSelectItem?: (itemId: string) => void;
}

export function SheetItemGroups({
  groups,
  sheetId,
  isOwner,
  isEditMode,
  activeItemId,
  onSelectItem,
}: SheetItemGroupsProps) {
  return (
    <GroupAccordion groups={groups}>
      {(items) => (
        <ul>
          {items.map((item, index) => (
            <SheetTableRow
              index={index}
              isActive={item.id === activeItemId}
              isEditMode={isEditMode}
              isOwner={isOwner}
              item={item}
              key={item.id}
              sheetId={sheetId}
              onSelect={onSelectItem}
            />
          ))}
        </ul>
      )}
    </GroupAccordion>
  );
}
