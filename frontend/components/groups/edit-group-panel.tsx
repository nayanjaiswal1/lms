"use client";

import * as React from "react";
import { Pencil } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { GroupAvatar } from "@/components/groups/group-avatar";
import { GroupForm } from "@/components/groups/group-form";
import type { Group } from "@/lib/server/groups";

interface EditGroupPanelProps {
  group: Group;
  triggerSize?: "default" | "sm" | "icon";
  triggerVariant?: "default" | "outline" | "ghost";
}

export function EditGroupPanel({ group, triggerSize = "sm", triggerVariant = "outline" }: EditGroupPanelProps) {
  const [open, setOpen] = React.useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button aria-label={triggerSize === "icon" ? `Edit ${group.name}` : undefined} size={triggerSize} variant={triggerVariant}>
          <Pencil aria-hidden className={triggerSize === "icon" ? "h-3.5 w-3.5" : "me-1.5 h-4 w-4"} />
          {triggerSize !== "icon" && "Edit group"}
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Edit group</DialogTitle>
        </DialogHeader>
        <div className="flex justify-center">
          <GroupAvatar editable groupId={group.id} imageUrl={group.image_url} name={group.name} size="lg" />
        </div>
        <GroupForm editingGroup={group} groups={[]} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
