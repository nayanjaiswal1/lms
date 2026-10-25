"use client";

import { GroupAccordion } from "@/components/paths/group-accordion";
import { PathTableRow } from "@/components/paths/path-table-row";
import type { ItemGroup } from "@/lib/paths/group-items";

interface PathItemGroupsProps {
  groups: ItemGroup[];
  pathId: string;
  isOwner: boolean;
  isEditMode: boolean;
  activeItemId?: string | null;
  onSelectItem?: (itemId: string) => void;
}

export function PathItemGroups({
  groups,
  pathId,
  isOwner,
  isEditMode,
  activeItemId,
  onSelectItem,
}: PathItemGroupsProps) {
  return (
    <GroupAccordion groups={groups}>
      {(items) => (
        <ul>
          {items.map((item, index) => (
            <PathTableRow
              index={index}
              isActive={item.id === activeItemId}
              isEditMode={isEditMode}
              isOwner={isOwner}
              item={item}
              key={item.id}
              pathId={pathId}
              onSelect={onSelectItem}
            />
          ))}
        </ul>
      )}
    </GroupAccordion>
  );
}
