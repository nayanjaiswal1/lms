"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { removeGroupMemberAction } from "../actions";

interface RemoveMemberButtonProps {
  slug: string;
  userId: string;
  name: string;
}

export function RemoveMemberButton({ slug, userId, name }: RemoveMemberButtonProps) {
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();

  function remove() {
    startTransition(async () => {
      const result = await removeGroupMemberAction(slug, userId);
      if (result.ok) toast.success(`${name} left the group.`);
      else toast.error(result.error ?? "Couldn't remove this person.");
      setOpen(false);
    });
  }

  return (
    <>
      <Button className="shrink-0" size="sm" variant="ghost" onClick={() => setOpen(true)}>
        Remove
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Remove"
        description="They lose access to the features in this group's preview. Their data is kept."
        open={open}
        pending={isPending}
        title={`Remove ${name} from the group?`}
        onConfirm={remove}
        onOpenChange={setOpen}
      />
    </>
  );
}
