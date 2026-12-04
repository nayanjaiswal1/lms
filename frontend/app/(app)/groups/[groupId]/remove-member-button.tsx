"use client";

import * as React from "react";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { removeGroupMemberAction } from "@/app/(app)/groups/actions";

interface RemoveMemberButtonProps {
  groupId: string;
  userId: string;
  userName: string;
}

export function RemoveMemberButton({ groupId, userId, userName }: RemoveMemberButtonProps) {
  const [pending, setPending] = React.useState(false);
  const [confirmOpen, setConfirmOpen] = React.useState(false);

  async function handleRemove() {
    setPending(true);
    const result = await removeGroupMemberAction(groupId, userId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`${userName} removed from group.`);
  }

  return (
    <>
      <Button
        aria-label={`Remove ${userName} from group`}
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
        description={`${userName} will lose access to this group's content and progress tracking.`}
        open={confirmOpen}
        pending={pending}
        title={`Remove ${userName} from group?`}
        onConfirm={handleRemove}
        onOpenChange={setConfirmOpen}
      />
    </>
  );
}
