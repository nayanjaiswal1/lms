import type { GroupMeta, PathItem } from "@/lib/server/paths";
import { PathTableRow } from "@/components/paths/path-table-row";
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
    <div className="table-responsive">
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
      ) : (
        <PathItemGroups
          activeItemId={activeItemId}
          groups={groupItems(items, groupBy, groupMeta)}
          isEditMode={isEditMode}
          isOwner={isOwner}
          pathId={pathId}
          onSelectItem={onSelectItem}
        />
      )}
    </div>
  );
}
