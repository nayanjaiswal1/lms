"use client";

import * as React from "react";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { removeGroupMentorAction } from "@/lib/groups/actions";

interface RemoveMentorButtonProps {
  groupId: string;
  userId: string;
  userName: string;
}

export function RemoveMentorButton({ groupId, userId, userName }: RemoveMentorButtonProps) {
  const [pending, setPending] = React.useState(false);
  const [confirmOpen, setConfirmOpen] = React.useState(false);

  async function handleRemove() {
    setPending(true);
    const result = await removeGroupMentorAction(groupId, userId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`${userName} removed as mentor.`);
  }

  return (
    <>
      <Button
        aria-label={`Remove ${userName} as mentor`}
        disabled={pending}
        size="icon"
        variant="ghost"
        onClick={() => setConfirmOpen(true)}
      >
        <Trash2 aria-hidden className="h-4 w-4 text-destructive" />
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Remove"
        description={`${userName} will be unassigned as mentor for this group.`}
        open={confirmOpen}
        pending={pending}
        title={`Remove ${userName} as mentor?`}
        onConfirm={handleRemove}
        onOpenChange={setConfirmOpen}
      />
    </>
  );
}
