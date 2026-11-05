"use client";

import { GroupAccordion } from "@/components/paths/group-accordion";
import { PathTableRow } from "@/components/paths/path-table-row";
import { GroupEditBar } from "@/components/paths/group-edit-bar";
import type { GroupMeta } from "@/lib/server/paths";
import type { ItemGroup } from "@/lib/paths/group-items";

interface PathItemGroupsProps {
  groups: ItemGroup[];
  pathId: string;
  isOwner: boolean;
  isEditMode: boolean;
  activeItemId?: string | null;
  hideCategory?: boolean;
  groupMeta?: Record<string, GroupMeta>;
  onSelectItem?: (itemId: string) => void;
}

export function PathItemGroups({
  groups,
  pathId,
  isOwner,
  isEditMode,
  activeItemId,
  hideCategory,
  groupMeta,
  onSelectItem,
}: PathItemGroupsProps) {
  return (
    <GroupAccordion groups={groups}>
      {(items, group) => (
        <>
        {isOwner && isEditMode && items[0]?.group_path?.[0] === group.label && (
          <GroupEditBar groupMeta={groupMeta} items={items} pathId={pathId} phase={group.label} />
        )}
        <ul className="divide-y divide-border">
          {items.map((item) => (
            <PathTableRow
              hideCategory={hideCategory}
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
        </>
      )}
    </GroupAccordion>
  );
}
