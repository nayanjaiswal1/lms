"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import { ChevronRight, MessageSquare, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { cn } from "@/lib/utils";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { CreateGroupPanel } from "@/components/groups/create-group-panel";
import { EditGroupPanel } from "@/components/groups/edit-group-panel";
import { GroupAvatar } from "@/components/groups/group-avatar";
import { MoveGroupSelect } from "@/components/groups/move-group-select";
import { archiveGroupAction, moveGroupAction } from "@/app/(app)/groups/actions";
import ROUTES from "@/lib/routes";
import type { Group, GroupNode, GroupOption, OrgMemberSummary } from "@/lib/server/groups";

const DROP_HIGHLIGHT = ["ring-2", "ring-primary", "bg-primary/5"];

interface GroupTreeNodeProps {
  node: GroupNode;
  depth: number;
  allGroups: Group[];
  mode: "manage" | "picker";
  selectedId?: string;
  onSelect?: (id: string) => void;
  options?: GroupOption[];
  orgMembers?: OrgMemberSummary[];
}

export function GroupTreeNode({ node, depth, allGroups, mode, selectedId, onSelect, options = [], orgMembers = [] }: GroupTreeNodeProps) {
  const [open, setOpen] = useState(true);
  const [archiveState, setArchiveState] = useState<"idle" | "confirm" | "pending">("idle");
  const rowRef = useRef<HTMLDivElement>(null);
  const hasChildren = node.children.length > 0;

  function handleDragOver(e: React.DragEvent) {
    if (mode !== "manage") return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
  }

  function handleDragEnter(e: React.DragEvent) {
    if (mode !== "manage") return;
    e.preventDefault();
    rowRef.current?.classList.add(...DROP_HIGHLIGHT);
  }

  function handleDragLeave() {
    rowRef.current?.classList.remove(...DROP_HIGHLIGHT);
  }

  async function handleDrop(e: React.DragEvent) {
    if (mode !== "manage") return;
    e.preventDefault();
    rowRef.current?.classList.remove(...DROP_HIGHLIGHT);
    const draggedId = e.dataTransfer.getData("text/plain");
    if (!draggedId || draggedId === node.id) return;
    const res = await moveGroupAction(draggedId, node.id);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success(`Moved into ${node.name}.`);
  }

  function requestArchive() {
    if (node.child_count > 0) {
      toast.error("Move or archive this group's sub-groups first.");
      return;
    }
    setArchiveState("confirm");
  }

  async function handleArchive() {
    setArchiveState("pending");
    const res = await archiveGroupAction(node.id);
    if (res.error) {
      toast.error(res.error);
      setArchiveState("confirm");
      return;
    }
    toast.success("Group archived.");
    setArchiveState("idle");
  }

  const label = (
    <>
      <span className="truncate font-medium">{node.name}</span>
      {node.level_label && <span className="shrink-0 text-xs text-muted-foreground">({node.level_label})</span>}
      <span className="shrink-0 text-xs text-muted-foreground">
        {node.member_count} {node.member_count === 1 ? "member" : "members"}
      </span>
      {mode === "manage" && node.unresolved_count > 0 && (
        <span className="shrink-0 rounded-sm bg-primary/10 px-1.5 py-0.5 text-xs font-medium text-primary">{node.unresolved_count} unresolved</span>
      )}
      {mode === "manage" && node.status === "active" && !node.lead_mentor_id && (
        <span className="shrink-0 rounded-sm bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">No mentor</span>
      )}
    </>
  );

  return (
    <div>
      <div
        className={cn(
          "group flex items-center gap-1.5 rounded-md px-1.5 py-1.5 text-sm",
          mode === "picker" && selectedId === node.id ? "bg-primary/10 font-medium text-primary" : "text-foreground hover:bg-muted",
          mode === "manage" && "cursor-grab active:cursor-grabbing",
        )}
        draggable={mode === "manage"}
        ref={rowRef}
        // eslint-disable-next-line no-restricted-syntax -- tree indent depth is unbounded/dynamic, can't be a fixed Tailwind class
        style={{ paddingInlineStart: `${depth * 14 + 4}px` }}
        onDragEnter={handleDragEnter}
        onDragLeave={handleDragLeave}
        onDragOver={handleDragOver}
        onDragStart={(e) => {
          e.dataTransfer.setData("text/plain", node.id);
          e.dataTransfer.effectAllowed = "move";
        }}
        onDrop={handleDrop}
      >
        <Button aria-label={hasChildren ? (open ? "Collapse" : "Expand") : undefined}
          className={cn("touch-target h-5 w-5 shrink-0 p-0 text-muted-foreground", !hasChildren && (mode === "picker" ? "hidden" : "invisible"))}
          type="button"
          variant="unstyled"
          onClick={() => setOpen((o) => !o)}
        >
          <ChevronRight aria-hidden className={cn("h-3.5 w-3.5 transition-transform duration-fast", open && "rotate-90")} />
        </Button>

        {mode === "picker" ? (
          <Button className="flex min-w-0 flex-1 items-center gap-1.5 py-0.5 text-start" type="button" variant="unstyled" onClick={() => onSelect?.(node.id)}>
            {label}
          </Button>
        ) : (
          <Link className="flex min-w-0 flex-1 items-center gap-2 py-0.5" href={ROUTES.group(node.id)}>
            <GroupAvatar groupId={node.id} imageUrl={node.image_url} name={node.name} />
            {label}
          </Link>
        )}

        {mode === "manage" && (
          <div className="flex shrink-0 items-center gap-0.5 lg:opacity-0 lg:transition-opacity lg:duration-fast lg:group-hover:opacity-100 lg:focus-within:opacity-100">
            <MoveGroupSelect
              className="hidden w-[160px] md:flex"
              currentParentId={node.parent_id}
              groupId={node.id}
              groupName={node.name}
              options={options}
            />
            <Button asChild aria-label={`Open chat for ${node.name}`} size="icon" variant="ghost">
              <Link href={ROUTES.groupTab(node.id, "chat")}>
                <MessageSquare aria-hidden className="h-3.5 w-3.5" />
              </Link>
            </Button>
            <EditGroupPanel group={node} triggerSize="icon" triggerVariant="ghost" />
            <CreateGroupPanel groups={allGroups} orgMembers={orgMembers} presetParentId={node.id} triggerLabel="Add sub-group" triggerSize="icon" triggerVariant="ghost" />
            <Button
              aria-label={`Archive ${node.name}`}
              disabled={archiveState === "pending"}
              size="icon"
              variant="ghost"
              onClick={requestArchive}
            >
              <Trash2 aria-hidden className="h-3.5 w-3.5 text-destructive" />
            </Button>
          </div>
        )}
      </div>

      <ConfirmDialog
        destructive
        confirmLabel="Archive"
        description={`This archives "${node.name}". It can be restored later, but it will disappear from active views.`}
        open={archiveState === "confirm" || archiveState === "pending"}
        pending={archiveState === "pending"}
        title={`Archive ${node.name}?`}
        onConfirm={handleArchive}
        onOpenChange={(o) => !o && setArchiveState("idle")}
      />

      {open && hasChildren && (
        <div>
          {node.children.map((child) => (
            <GroupTreeNode
              allGroups={allGroups}
              depth={depth + 1}
              key={child.id}
              mode={mode}
              node={child}
              options={options}
              orgMembers={orgMembers}
              selectedId={selectedId}
              onSelect={onSelect}
            />
          ))}
        </div>
      )}
    </div>
  );
}
