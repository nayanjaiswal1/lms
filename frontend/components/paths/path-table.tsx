import type { GroupMeta, PathItem } from "@/lib/server/paths";
import { PathTableRow } from "@/components/paths/path-table-row";
import { RevealRowOnLoad } from "@/components/paths/reveal-row-on-load";
import { PathItemGroups } from "@/components/paths/path-item-groups";
import { AddItemInlineRow } from "@/components/paths/add-item-inline-row";
import { groupItems, type GroupBy } from "@/lib/paths/group-items";

interface PathTableProps {
  pathId: string;
  items: PathItem[];
  isOwner: boolean;
  isEditMode: boolean;
  groupBy: GroupBy;
  groupMeta?: Record<string, GroupMeta>;
  isAdding: boolean;
  cancelAddItemHref: string;
  activeItemId?: string | null;
  onSelectItem?: (itemId: string) => void;
}

export function PathTable({
  pathId,
  items,
  isOwner,
  isEditMode,
  groupBy,
  groupMeta,
  isAdding,
  cancelAddItemHref,
  activeItemId,
  onSelectItem,
}: PathTableProps) {
  return (
    <div className="w-full overflow-x-auto">
      {isOwner && isEditMode && isAdding && (
        <div className="border-b border-border p-3">
          <AddItemInlineRow cancelHref={cancelAddItemHref} pathId={pathId} />
        </div>
      )}

      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground py-6 text-center">
          {isOwner ? "No problems yet — add your first one." : "This path has no problems yet."}
        </p>
      ) : groupBy === "none" ? (
        <ul className="card-base divide-y divide-border overflow-hidden rounded-lg p-0">
          <RevealRowOnLoad />
          {items.map((item) => (
            <PathTableRow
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
      ) : (
        <PathItemGroups
          activeItemId={activeItemId}
          groups={groupItems(items, groupBy, groupMeta)}
          groupMeta={groupMeta}
          hideCategory={groupBy === "topic"}
          isEditMode={isEditMode}
          isOwner={isOwner}
          pathId={pathId}
          onSelectItem={onSelectItem}
        />
      )}
    </div>
  );
}
