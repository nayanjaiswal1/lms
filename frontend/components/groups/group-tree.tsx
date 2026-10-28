import { GroupTreeNode } from "@/components/groups/group-tree-node";
import { UngroupedDropZone } from "@/components/groups/ungrouped-drop-zone";
import type { Group, GroupNode, GroupOption, OrgMemberSummary } from "@/lib/server/groups";

interface GroupTreeProps {
  roots: GroupNode[];
  allGroups: Group[];
  mode: "manage" | "picker";
  selectedId?: string;
  onSelect?: (id: string) => void;
  options?: GroupOption[];
  orgMembers?: OrgMemberSummary[];
}

export function GroupTree({ roots, allGroups, mode, selectedId, onSelect, options = [], orgMembers = [] }: GroupTreeProps) {
  if (mode === "picker" && roots.length === 0) {
    return <p className="text-sm text-muted-foreground">No groups yet.</p>;
  }

  return (
    <div className="flex flex-col gap-0.5">
      {mode === "manage" && <UngroupedDropZone />}
      {roots.map((node) => (
        <GroupTreeNode
          allGroups={allGroups}
          depth={0}
          key={node.id}
          mode={mode}
          node={node}
          options={options}
          orgMembers={orgMembers}
          selectedId={selectedId}
          onSelect={onSelect}
        />
      ))}
    </div>
  );
}
