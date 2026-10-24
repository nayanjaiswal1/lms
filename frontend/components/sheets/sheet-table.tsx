import type { SheetItem } from "@/lib/server/sheets";
import { SheetTableRow } from "@/components/sheets/sheet-table-row";
import { SheetItemGroups } from "@/components/sheets/sheet-item-groups";
import { AddItemInlineRow } from "@/components/sheets/add-item-inline-row";
import { groupItems, type GroupBy } from "@/lib/sheets/group-items";

interface SheetTableProps {
  sheetId: string;
  items: SheetItem[];
  isOwner: boolean;
  isEditMode: boolean;
  groupBy: GroupBy;
  isAdding: boolean;
  cancelAddItemHref: string;
  activeItemId?: string | null;
  onSelectItem?: (itemId: string) => void;
}

export function SheetTable({
  sheetId,
  items,
  isOwner,
  isEditMode,
  groupBy,
  isAdding,
  cancelAddItemHref,
  activeItemId,
  onSelectItem,
}: SheetTableProps) {
  return (
    <div className="table-responsive">
      {isOwner && isEditMode && isAdding && (
        <div className="border-b border-border p-3">
          <AddItemInlineRow cancelHref={cancelAddItemHref} sheetId={sheetId} />
        </div>
      )}

      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground py-6 text-center">
          {isOwner ? "No problems yet — add your first one." : "This sheet has no problems yet."}
        </p>
      ) : groupBy === "none" ? (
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
      ) : (
        <SheetItemGroups
          activeItemId={activeItemId}
          groups={groupItems(items, groupBy)}
          isEditMode={isEditMode}
          isOwner={isOwner}
          sheetId={sheetId}
          onSelectItem={onSelectItem}
        />
      )}
    </div>
  );
}
