"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { setPlatformStaffRoleAction } from "./staff-actions";

interface DemoteStaffButtonProps {
  userId: string;
  name: string;
  isOwner?: boolean;
}

export function DemoteStaffButton({ userId, name, isOwner = false }: DemoteStaffButtonProps) {
  const [isPending, startTransition] = useTransition();

  function demote() {
    startTransition(async () => {
      const result = await setPlatformStaffRoleAction(userId, "user");
      if (result.ok) toast.success(`${name} is no longer platform staff.`);
      else toast.error(result.error ?? "Couldn't remove this person from staff.");
    });
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button disabled={isPending} size="sm" variant="ghost">
          Remove
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{isOwner ? `Remove ${name} as Platform owner?` : `Remove ${name} from platform staff?`}</AlertDialogTitle>
          <AlertDialogDescription>
            {isOwner
              ? "They lose the owner role and all platform console access, and are signed out everywhere. They keep their account and organization memberships. This is recorded in the audit log."
              : "They keep their account and organization memberships but lose access to the platform console."}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep as staff</AlertDialogCancel>
          <AlertDialogAction onClick={demote}>Remove from staff</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
