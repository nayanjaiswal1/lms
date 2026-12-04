"use client";

import * as React from "react";
import { RotateCw, X } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { resendGroupInvitationAction, revokeGroupInvitationAction } from "@/app/(app)/groups/actions";

interface InviteRowActionsProps {
  groupId: string;
  invitationId: string;
  email: string;
}

export function InviteRowActions({ groupId, invitationId, email }: InviteRowActionsProps) {
  const [pending, setPending] = React.useState(false);
  const [confirmOpen, setConfirmOpen] = React.useState(false);

  async function handleResend() {
    setPending(true);
    const result = await resendGroupInvitationAction(groupId, invitationId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`Invite resent to ${email}.`);
  }

  async function handleRevoke() {
    setPending(true);
    const result = await revokeGroupInvitationAction(groupId, invitationId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`Invite to ${email} revoked.`);
  }

  return (
    <div className="flex justify-end gap-1">
      <Button
        aria-label={`Resend invite to ${email}`}
        className="touch-target"
        disabled={pending}
        size="icon"
        variant="ghost"
        onClick={handleResend}
      >
        <RotateCw aria-hidden className="h-4 w-4" />
      </Button>
      <Button
        aria-label={`Revoke invite to ${email}`}
        className="touch-target"
        disabled={pending}
        size="icon"
        variant="ghost"
        onClick={() => setConfirmOpen(true)}
      >
        <X aria-hidden className="h-4 w-4 text-destructive" />
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Revoke"
        description={`This revokes the pending invite to ${email}. They will no longer be able to join with this link.`}
        open={confirmOpen}
        pending={pending}
        title="Revoke invite?"
        onConfirm={handleRevoke}
        onOpenChange={setConfirmOpen}
      />
    </div>
  );
}
