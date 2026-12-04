"use client";

import { useState, useTransition } from "react";
import { Ban, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { disableRoleAction, enableRoleAction } from "@/app/(app)/admin/rbac/roles/actions";

interface Props {
  roleId: string;
  roleName: string;
  isActive: boolean;
}

export function RoleActionsMenu({ roleId, roleName, isActive }: Props) {
  const [isPending, startTransition] = useTransition();
  const [confirmOpen, setConfirmOpen] = useState(false);

  function handleEnable() {
    startTransition(async () => {
      const result = await enableRoleAction(roleId);
      if (result.error) toast.error(result.error);
      else toast.success(`${roleName} enabled.`);
    });
  }

  function handleDisable() {
    startTransition(async () => {
      const result = await disableRoleAction(roleId);
      if (result.error) toast.error(result.error);
      else toast.success(`${roleName} disabled.`);
    });
  }

  if (!isActive) {
    return (
      <Button
        aria-label={`Enable ${roleName}`}
        className="touch-target text-muted-foreground hover:text-foreground"
        disabled={isPending}
        size="sm"
        variant="ghost"
        onClick={handleEnable}
      >
        <RotateCcw aria-hidden className="h-4 w-4" />
      </Button>
    );
  }

  return (
    <>
      <Button
        aria-label={`Disable ${roleName}`}
        className="touch-target text-muted-foreground hover:text-destructive"
        disabled={isPending}
        size="sm"
        variant="ghost"
        onClick={() => setConfirmOpen(true)}
      >
        <Ban aria-hidden className="h-4 w-4" />
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Disable"
        description={`Members assigned "${roleName}" will lose the permissions it grants. You can re-enable it later.`}
        open={confirmOpen}
        pending={isPending}
        title={`Disable ${roleName}?`}
        onConfirm={handleDisable}
        onOpenChange={setConfirmOpen}
      />
    </>
  );
}
