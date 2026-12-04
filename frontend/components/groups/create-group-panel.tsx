"use client";

import * as React from "react";
import { Plus } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { GroupForm } from "@/components/groups/group-form";
import type { Group, OrgMemberSummary } from "@/lib/server/groups";

interface CreateGroupPanelProps {
  groups: Group[];
  orgMembers?: OrgMemberSummary[];
  presetParentId?: string;
  triggerLabel?: string;
  triggerVariant?: "default" | "outline" | "ghost";
  triggerSize?: "default" | "sm" | "icon";
}

// Client island hosting the create-group dialog: the page-level "New group"
// button and each tree node's "add sub-group" affordance (via presetParentId).
export function CreateGroupPanel({
  groups,
  orgMembers,
  presetParentId,
  triggerLabel = "New group",
  triggerVariant = "default",
  triggerSize = "default",
}: CreateGroupPanelProps) {
  const [open, setOpen] = React.useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button aria-label={triggerSize === "icon" ? triggerLabel : undefined} size={triggerSize} variant={triggerVariant}>
          <Plus aria-hidden className="h-4 w-4" />
          {triggerSize !== "icon" && triggerLabel}
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>New group</DialogTitle>
        </DialogHeader>
        <GroupForm groups={groups} orgMembers={orgMembers} presetParentId={presetParentId} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
